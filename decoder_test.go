package rrclient

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

func frame(payload []byte) []byte {
	return concat(u32le(uint32(len(payload))), payload)
}

func TestDecodeResponse(t *testing.T) {
	tests := []struct {
		name          string
		input         []byte
		want          Value
		wantErr       bool
		wantServerErr bool
	}{
		{
			name:  "nil",
			input: frame([]byte{tagNil}),
			want:  Value{Kind: KindNil},
		},
		{
			name:  "string",
			input: frame(concat([]byte{tagStr}, u32le(6), []byte("numeez"))),
			want:  Value{Kind: KindStr, Str: []byte("numeez")},
		},
		{
			name:  "empty string",
			input: frame(concat([]byte{tagStr}, u32le(0))),
			want:  Value{Kind: KindStr, Str: []byte{}},
		},
		{
			name:  "int",
			input: frame(concat([]byte{tagInt}, u64le(1))),
			want:  Value{Kind: KindInt, Int: 1},
		},
		{
			name:  "double",
			input: frame(concat([]byte{tagDbl}, f64le(2.5))),
			want:  Value{Kind: KindDbl, Dbl: 2.5},
		},
		{
			name:  "array",
			input: frame(concat([]byte{tagArr}, u32le(1), []byte{tagStr}, u32le(1), []byte("k"))),
			want:  Value{Kind: KindArr, Arr: []Value{{Kind: KindStr, Str: []byte("k")}}},
		},
		{
			name:  "trailing bytes after frame are left unread",
			input: concat(frame([]byte{tagNil}), []byte{0xaa, 0xbb}),
			want:  Value{Kind: KindNil},
		},
		{
			name:          "server error",
			input:         frame(concat([]byte{tagErr}, u32le(1), u32le(3), []byte("bad"))),
			wantErr:       true,
			wantServerErr: true,
		},
		{
			name:    "empty input",
			input:   []byte{},
			wantErr: true,
		},
		{
			name:    "length truncated",
			input:   []byte{0x05, 0x00},
			wantErr: true,
		},
		{
			name:    "zero length",
			input:   u32le(0),
			wantErr: true,
		},
		{
			name:    "payload shorter than length",
			input:   concat(u32le(10), []byte{tagNil}),
			wantErr: true,
		},
		{
			name:    "length over limit",
			input:   u32le(maxLen + 1),
			wantErr: true,
		},
		{
			name:    "extra bytes inside frame",
			input:   frame([]byte{tagNil, tagNil}),
			wantErr: true,
		},
		{
			name:    "value truncated inside frame",
			input:   frame(concat([]byte{tagStr}, u32le(5), []byte("hi"))),
			wantErr: true,
		},
		{
			name:    "unknown tag inside frame",
			input:   frame([]byte{9}),
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeResponse(bytes.NewReader(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %+v", got)
				}
				var se *ServerError
				if isServerErr := errors.As(err, &se); isServerErr != tc.wantServerErr {
					t.Errorf("errors.As(*ServerError) = %v, want %v (err: %v)", isServerErr, tc.wantServerErr, err)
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

func TestDecodeServerError(t *testing.T) {
	tests := []struct {
		name          string
		input         []byte
		wantServerErr bool
		wantCode      uint32
		wantMsg       string
	}{
		{
			name:          "error with message",
			input:         concat([]byte{tagErr}, u32le(1), u32le(13), []byte("expect string")),
			wantServerErr: true,
			wantCode:      1,
			wantMsg:       "expect string",
		},
		{
			name:          "error with empty message",
			input:         concat([]byte{tagErr}, u32le(2), u32le(0)),
			wantServerErr: true,
			wantCode:      2,
			wantMsg:       "",
		},
		{
			name:          "error inside array",
			input:         concat([]byte{tagArr}, u32le(1), []byte{tagErr}, u32le(1), u32le(3), []byte("bad")),
			wantServerErr: true,
			wantCode:      1,
			wantMsg:       "bad",
		},
		{
			name:  "missing code",
			input: []byte{tagErr},
		},
		{
			name:  "missing message length",
			input: concat([]byte{tagErr}, u32le(1)),
		},
		{
			name:  "message truncated",
			input: concat([]byte{tagErr}, u32le(1), u32le(10), []byte("abc")),
		},
		{
			name:  "message over limit",
			input: concat([]byte{tagErr}, u32le(1), u32le(maxLen+1)),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeValue(bytes.NewReader(tc.input))
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			var se *ServerError
			isServerErr := errors.As(err, &se)
			if isServerErr != tc.wantServerErr {
				t.Fatalf("errors.As(*ServerError) = %v, want %v (err: %v)", isServerErr, tc.wantServerErr, err)
			}
			if !tc.wantServerErr {
				return
			}
			if se.Code != tc.wantCode {
				t.Errorf("code: got %d, want %d", se.Code, tc.wantCode)
			}
			if se.Msg != tc.wantMsg {
				t.Errorf("message: got %q, want %q", se.Msg, tc.wantMsg)
			}
			if se.Error() == "" {
				t.Error("Error() returned an empty string")
			}
		})
	}
}

func TestDecodeValueDepth(t *testing.T) {
	tests := []struct {
		name    string
		levels  int
		wantErr bool
	}{
		{name: "one level", levels: 1},
		{name: "at max depth", levels: maxDepth},
		{name: "one over max depth", levels: maxDepth + 1, wantErr: true},
		{name: "far over max depth", levels: 100000, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeValue(bytes.NewReader(nestedArrays(tc.levels)))
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			depth := 0
			for got.Kind == KindArr {
				if len(got.Arr) != 1 {
					t.Fatalf("level %d: got %d elements, want 1", depth, len(got.Arr))
				}
				got = got.Arr[0]
				depth++
			}
			if depth != tc.levels {
				t.Errorf("got %d levels, want %d", depth, tc.levels)
			}
			if got.Kind != KindNil {
				t.Errorf("innermost value: got kind %v, want KindNil", got.Kind)
			}
		})
	}
}