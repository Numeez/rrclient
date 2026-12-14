package main

import "encoding/binary"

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
