package protocol

import (
	"bufio"
	"bytes"
	"testing"
)

func TestEncodeArrayOfBulkStrings_RoundTrip(t *testing.T) {
	parts := [][]byte{[]byte("SET"), []byte("k"), []byte("v\nx")}
	enc := EncodeArrayOfBulkStrings(parts)
	args, err := ReadArrayOfBulkStrings(bufio.NewReader(bytes.NewReader(enc)))
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 3 {
		t.Fatalf("len %d", len(args))
	}
	for i := range parts {
		if string(args[i]) != string(parts[i]) {
			t.Fatalf("idx %d got %q", i, string(args[i]))
		}
	}
}
