package protocol

import (
	"bufio"
	"bytes"
	"testing"
)

func FuzzReadArrayOfBulkStrings(f *testing.F) {
	f.Add([]byte("*1\r\n$1\r\na\r\n"))
	f.Add([]byte("*2\r\n$1\r\na\r\n$1\r\nb\r\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		rd := bufio.NewReader(bytes.NewReader(b))
		_, _ = ReadArrayOfBulkStrings(rd)
	})
}
