package protocol

import (
	"bufio"
	"bytes"
	"io"
	"testing"
)

var benchCmd = [][]byte{[]byte("SET"), []byte("mykey"), []byte("myvalue")}

func BenchmarkEncodeArrayOfBulkStrings(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = EncodeArrayOfBulkStrings(benchCmd)
	}
}

func BenchmarkDecodeCommandPayload(b *testing.B) {
	payload := EncodeArrayOfBulkStrings(benchCmd)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := DecodeCommandPayload(payload)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReadArrayOfBulkStrings(b *testing.B) {
	payload := EncodeArrayOfBulkStrings(benchCmd)
	r := bytes.NewReader(payload)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = r.Seek(0, io.SeekStart)
		_, err := ReadArrayOfBulkStrings(bufio.NewReader(r))
		if err != nil {
			b.Fatal(err)
		}
	}
}
