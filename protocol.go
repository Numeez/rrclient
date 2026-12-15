package rrclient

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

type Kind int

type ServerError struct {
	Code uint32
	Msg  string
}

func (se *ServerError) Error() string {
	return fmt.Sprintf("failed with error code (%d) message: %s", se.Code, se.Msg)
}

const (
	tagNil = 0
	tagErr = 1
	tagStr = 2
	tagInt = 3
	tagDbl = 4
	tagArr = 5
)

const (
	KindNil Kind = iota
	KindStr
	KindInt
	KindDbl
	KindArr
)

func (k Kind) String() string {
	switch k {
	case KindNil:
		return "nil"
	case KindStr:
		return "str"
	case KindInt:
		return "int"
	case KindDbl:
		return "dbl"
	case KindArr:
		return "arr"
	default:
		return fmt.Sprintf("Kind(%d)", int(k))
	}
}

const maxLen = 32 << 20
const maxDepth = 32

type Value struct {
	Kind Kind
	Dbl  float64
	Int  int64
	Str  []byte
	Arr  []Value
}

func encodeRequest(args []string) []byte {
	lengthOfBuffer := 4
	for _, str := range args {
		lengthOfBuffer += 4 + len(str)
	}
	buffer := make([]byte, 0, 4+lengthOfBuffer)
	buffer = binary.LittleEndian.AppendUint32(buffer, uint32(lengthOfBuffer))
	buffer = binary.LittleEndian.AppendUint32(buffer, uint32(len(args)))
	for _, str := range args {
		length := len(str)
		buffer = binary.LittleEndian.AppendUint32(buffer, uint32(length))
		buffer = append(buffer, str...)
	}
	return buffer
}

func decodeResponse(r io.Reader) (Value, error) {
	length, err := readU32(r)
	if err != nil {
		return Value{}, err
	}
	data, err := readBytes(r, length)
	if err != nil {
		return Value{}, err
	}
	if len(data) == 0 {
		return Value{}, errors.New("empty response")
	}
	br := bytes.NewReader(data)
	value, err := decodeValue(br)
	if err != nil {
		return Value{}, err
	}
	if br.Len() != 0 {
		return Value{}, fmt.Errorf("%d unexpected bytes after value", br.Len())
	}

	return value, nil

}

func readU32(r io.Reader) (uint32, error) {
	buffer := [4]byte{}
	_, err := io.ReadFull(r, buffer[:])
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(buffer[:]), nil

}

func readBytes(r io.Reader, n uint32) ([]byte, error) {
	if n > maxLen {
		return nil, fmt.Errorf("length %d exceeds limit %d", n, maxLen)
	}
	buffer := make([]byte, n)

	_, err := io.ReadFull(r, buffer)
	if err != nil {
		return nil, err
	}

	return buffer, nil

}

func decodeValue(r io.Reader) (Value, error) {
	return decodeValueDepth(r, 0)
}

func u32le(n uint32) []byte {
	return binary.LittleEndian.AppendUint32(nil, n)

}

func decodeValueDepth(r io.Reader, depth int) (Value, error) {
	var tag [1]byte
	_, err := io.ReadFull(r, tag[:])
	if err != nil {
		return Value{}, err
	}
	switch tag[0] {
	case tagNil:
		return Value{Kind: KindNil}, nil
	case tagStr:
		length, err := readU32(r)
		if err != nil {
			return Value{}, err
		}
		data, err := readBytes(r, length)
		if err != nil {
			return Value{}, err
		}
		return Value{Kind: KindStr, Str: data}, nil
	case tagInt:
		data, err := readBytes(r, 8)
		if err != nil {
			return Value{}, err
		}
		intValue := int64(binary.LittleEndian.Uint64(data))
		return Value{Kind: KindInt, Int: intValue}, nil
	case tagDbl:
		data, err := readBytes(r, 8)
		if err != nil {
			return Value{}, err
		}
		floatValue := math.Float64frombits(binary.LittleEndian.Uint64(data))
		return Value{Kind: KindDbl, Dbl: floatValue}, nil
	case tagErr:
		code, err := readU32(r)
		if err != nil {
			return Value{}, err
		}
		length, err := readU32(r)
		if err != nil {
			return Value{}, err
		}
		message, err := readBytes(r, length)
		if err != nil {
			return Value{}, err
		}
		return Value{}, &ServerError{Code: code, Msg: string(message)}
	case tagArr:
		if depth >= maxDepth {
			return Value{}, errors.New("recursion depth exceeded for parsing array")
		}
		count, err := readU32(r)
		if err != nil {
			return Value{}, err
		}
		if count > maxLen {
			return Value{}, fmt.Errorf("length %d exceeds limit %d", count, maxLen)
		}
		array := make([]Value, 0, min(count, 1024))
		for range count {
			value, err := decodeValueDepth(r, depth+1)
			if err != nil {
				return Value{}, err
			}
			array = append(array, value)

		}
		return Value{Kind: KindArr, Arr: array}, nil

	default:
		return Value{}, fmt.Errorf("unknown tag %d", tag[0])

	}

}
