package main

import (
	"bytes"
	"testing"
)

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
