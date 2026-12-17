package rrclient

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
	"testing"
)

func u64le(n uint64) []byte {
	return binary.LittleEndian.AppendUint64(nil, n)
}
func u32le(n uint32) []byte {
	return binary.LittleEndian.AppendUint32(nil, n)

}

func f64le(f float64) []byte {
	return u64le(math.Float64bits(f))
}

func concat(parts ...[]byte) []byte {
	var out []byte
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func nestedArrays(levels int) []byte {
	var out []byte
	for range levels {
		out = append(out, tagArr)
		out = append(out, u32le(1)...)
	}
	return append(out, tagNil)
}

func TestEncodeRequest(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []byte
	}{
		{
			name: "no args",
			args: []string{},
			want: []byte{
				0x04, 0, 0, 0,
				0x00, 0, 0, 0,
			},
		},
		{
			name: "single arg",
			args: []string{"keys"},
			want: []byte{
				0x0c, 0, 0, 0,
				0x01, 0, 0, 0,
				0x04, 0, 0, 0, 'k', 'e', 'y', 's',
			},
		},
		{
			name: "empty string arg",
			args: []string{"get", ""},
			want: []byte{
				0x0f, 0, 0, 0,
				0x02, 0, 0, 0,
				0x03, 0, 0, 0, 'g', 'e', 't',
				0x00, 0, 0, 0,
			},
		},
		{
			name: "set a 1",
			args: []string{"set", "a", "1"},
			want: []byte{
				0x15, 0, 0, 0,
				0x03, 0, 0, 0,
				0x03, 0, 0, 0, 's', 'e', 't',
				0x01, 0, 0, 0, 'a',
				0x01, 0, 0, 0, '1',
			},
		},
		{
			name: "multi-byte utf-8 counts bytes not characters",
			args: []string{"é"},
			want: []byte{
				0x0a, 0, 0, 0,
				0x01, 0, 0, 0,
				0x02, 0, 0, 0, 0xc3, 0xa9,
			},
		},
		{
			name: "length above 255 uses more than one byte",
			args: []string{string(bytes.Repeat([]byte("x"), 300))},
			want: append([]byte{
				0x34, 0x01, 0, 0,
				0x01, 0, 0, 0,
				0x2c, 0x01, 0, 0,
			}, bytes.Repeat([]byte("x"), 300)...),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := encodeRequest(tc.args)
			if !bytes.Equal(got, tc.want) {
				t.Errorf("bytes differ\n got: % x\nwant: % x", got, tc.want)
			}
			if cap(got) != len(got) {
				t.Errorf("expected exactly one allocation: cap %d != len %d", cap(got), len(got))
			}
		})
	}
}

func TestReadU32(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		want    uint32
		wantErr bool
	}{
		{name: "small", input: []byte{0x2c, 0, 0, 0}, want: 44},
		{name: "two bytes", input: []byte{0x2c, 0x01, 0, 0}, want: 300},
		{name: "max", input: []byte{0xff, 0xff, 0xff, 0xff}, want: math.MaxUint32},
		{name: "zero", input: []byte{0, 0, 0, 0}, want: 0},
		{name: "extra bytes left unread", input: []byte{0x05, 0, 0, 0, 0x99}, want: 5},
		{name: "truncated", input: []byte{0x2c, 0}, wantErr: true},
		{name: "empty", input: []byte{}, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readU32(bytes.NewReader(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got value %d", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestReadBytes(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		n       uint32
		want    []byte
		wantErr bool
	}{
		{name: "exact", input: []byte("My name is Numeez"), n: 17, want: []byte("My name is Numeez")},
		{name: "reads only n bytes", input: []byte("hello world"), n: 5, want: []byte("hello")},
		{name: "zero length", input: []byte{}, n: 0, want: []byte{}},
		{name: "binary data", input: []byte{0x00, 0xff, 0x10}, n: 3, want: []byte{0x00, 0xff, 0x10}},
		{name: "truncated", input: []byte("hello"), n: 20, wantErr: true},
		{name: "empty input", input: []byte{}, n: 1, wantErr: true},
		{name: "exactly at limit is allowed", input: make([]byte, maxLen), n: maxLen, want: make([]byte, maxLen)},
		{name: "over limit", input: nil, n: maxLen + 1, wantErr: true},
		{name: "max uint32", input: nil, n: math.MaxUint32, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readBytes(bytes.NewReader(tc.input), tc.n)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %d bytes", len(got))
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !bytes.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
			if uint32(len(got)) != tc.n {
				t.Errorf("got length %d, want %d", len(got), tc.n)
			}
		})
	}
}

func TestDecodeValue(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		want    Value
		wantErr bool
	}{
		{
			name:  "nil",
			input: []byte{tagNil},
			want:  Value{Kind: KindNil},
		},
		{
			name:  "string",
			input: concat([]byte{tagStr}, u32le(11), []byte("Hello world")),
			want:  Value{Kind: KindStr, Str: []byte("Hello world")},
		},
		{
			name:  "empty string is not nil",
			input: concat([]byte{tagStr}, u32le(0)),
			want:  Value{Kind: KindStr, Str: []byte{}},
		},
		{
			name:  "string with binary bytes",
			input: concat([]byte{tagStr}, u32le(3), []byte{0x00, 0xff, 0x0a}),
			want:  Value{Kind: KindStr, Str: []byte{0x00, 0xff, 0x0a}},
		},
		{
			name:  "positive int",
			input: concat([]byte{tagInt}, u64le(17)),
			want:  Value{Kind: KindInt, Int: 17},
		},
		{
			name:  "negative int",
			input: concat([]byte{tagInt}, []byte{0xfe, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}),
			want:  Value{Kind: KindInt, Int: -2},
		},
		{
			name:  "zero int",
			input: concat([]byte{tagInt}, u64le(0)),
			want:  Value{Kind: KindInt, Int: 0},
		},
		{
			name:  "max int",
			input: concat([]byte{tagInt}, u64le(math.MaxInt64)),
			want:  Value{Kind: KindInt, Int: math.MaxInt64},
		},
		{
			name:  "min int",
			input: concat([]byte{tagInt}, u64le(1<<63)),
			want:  Value{Kind: KindInt, Int: math.MinInt64},
		},
		{
			name:  "double",
			input: concat([]byte{tagDbl}, f64le(35.5)),
			want:  Value{Kind: KindDbl, Dbl: 35.5},
		},
		{
			name:  "negative double",
			input: concat([]byte{tagDbl}, f64le(-0.125)),
			want:  Value{Kind: KindDbl, Dbl: -0.125},
		},
		{
			name:  "double bytes are exact",
			input: concat([]byte{tagDbl}, []byte{0, 0, 0, 0, 0, 0, 0x25, 0x40}),
			want:  Value{Kind: KindDbl, Dbl: 10.5},
		},
		{
			name:  "infinite double",
			input: concat([]byte{tagDbl}, f64le(math.Inf(1))),
			want:  Value{Kind: KindDbl, Dbl: math.Inf(1)},
		},
		{
			name:    "empty input",
			input:   []byte{},
			wantErr: true,
		},
		{
			name:    "unknown tag",
			input:   []byte{9},
			wantErr: true,
		},
		{
			name:    "string missing length",
			input:   []byte{tagStr, 0x05},
			wantErr: true,
		},
		{
			name:    "string truncated",
			input:   concat([]byte{tagStr}, u32le(5), []byte("hi")),
			wantErr: true,
		},
		{
			name:    "string over limit",
			input:   concat([]byte{tagStr}, u32le(maxLen+1)),
			wantErr: true,
		},
		{
			name:    "int truncated",
			input:   concat([]byte{tagInt}, []byte{1, 0, 0, 0}),
			wantErr: true,
		},
		{
			name:    "double truncated",
			input:   []byte{tagDbl, 0, 0},
			wantErr: true,
		},
		{
			name:    "checking the error",
			input:   concat([]byte{tagErr, 2}, []byte("invalid command")),
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeValue(bytes.NewReader(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got  %+v\nwant %+v", got, tc.want)
			}
		})
	}
}

func TestDecodeArray(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		want    Value
		wantErr bool
	}{
		{
			name:  "empty array",
			input: concat([]byte{tagArr}, u32le(0)),
			want:  Value{Kind: KindArr, Arr: []Value{}},
		},
		{
			name:  "keys response",
			input: concat([]byte{tagArr}, u32le(2), []byte{tagStr}, u32le(4), []byte("name"), []byte{tagStr}, u32le(4), []byte("city")),
			want: Value{Kind: KindArr, Arr: []Value{
				{Kind: KindStr, Str: []byte("name")},
				{Kind: KindStr, Str: []byte("city")},
			}},
		},
		{
			name: "zquery response",
			input: concat(
				[]byte{tagArr}, u32le(4),
				[]byte{tagStr}, u32le(5), []byte("alice"),
				[]byte{tagDbl}, f64le(10),
				[]byte{tagStr}, u32le(3), []byte("bob"),
				[]byte{tagDbl}, f64le(20),
			),
			want: Value{Kind: KindArr, Arr: []Value{
				{Kind: KindStr, Str: []byte("alice")},
				{Kind: KindDbl, Dbl: 10},
				{Kind: KindStr, Str: []byte("bob")},
				{Kind: KindDbl, Dbl: 20},
			}},
		},
		{
			name:  "every element kind",
			input: concat([]byte{tagArr}, u32le(4), []byte{tagNil}, []byte{tagStr}, u32le(1), []byte("s"), []byte{tagInt}, u64le(uint64(1<<64-2)), []byte{tagDbl}, f64le(1.5)),
			want: Value{Kind: KindArr, Arr: []Value{
				{Kind: KindNil},
				{Kind: KindStr, Str: []byte("s")},
				{Kind: KindInt, Int: -2},
				{Kind: KindDbl, Dbl: 1.5},
			}},
		},
		{
			name: "nested array",
			input: concat(
				[]byte{tagArr}, u32le(2),
				[]byte{tagArr}, u32le(1), []byte{tagStr}, u32le(1), []byte("x"),
				[]byte{tagArr}, u32le(0),
			),
			want: Value{Kind: KindArr, Arr: []Value{
				{Kind: KindArr, Arr: []Value{{Kind: KindStr, Str: []byte("x")}}},
				{Kind: KindArr, Arr: []Value{}},
			}},
		},
		{
			name:    "missing count",
			input:   []byte{tagArr, 0x01},
			wantErr: true,
		},
		{
			name:    "fewer elements than count",
			input:   concat([]byte{tagArr}, u32le(3), []byte{tagNil}, []byte{tagNil}),
			wantErr: true,
		},
		{
			name:    "truncated element",
			input:   concat([]byte{tagArr}, u32le(1), []byte{tagStr}, u32le(5), []byte("ab")),
			wantErr: true,
		},
		{
			name:    "unknown tag in element",
			input:   concat([]byte{tagArr}, u32le(1), []byte{9}),
			wantErr: true,
		},
		{
			name:    "count over limit",
			input:   concat([]byte{tagArr}, u32le(maxLen+1)),
			wantErr: true,
		},
		{
			name:    "huge count with no elements",
			input:   concat([]byte{tagArr}, u32le(maxLen)),
			wantErr: true,
		},
		{
			name:    "nesting over max depth",
			input:   nestedArrays(maxDepth + 1),
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeValue(bytes.NewReader(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got  %+v\nwant %+v", got, tc.want)
			}
		})
	}
}
