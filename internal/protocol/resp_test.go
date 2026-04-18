package protocol

import (
	"bufio"
	"fmt"
	"strings"
	"testing"
)

func TestReadArrayOfBulkStrings(t *testing.T) {
	raw := "*3\r\n$3\r\nSET\r\n$3\r\nfoo\r\n$3\r\nbar\r\n"
	args, err := ReadArrayOfBulkStrings(bufio.NewReader(strings.NewReader(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 3 || string(args[0]) != "SET" || string(args[1]) != "foo" || string(args[2]) != "bar" {
		t.Fatalf("got %#v", args)
	}
}

func TestReadArrayOfBulkStrings_NewlineInBulk(t *testing.T) {
	val := "hello\nworld"
	raw := fmt.Sprintf("*2\r\n$3\r\nGET\r\n$%d\r\n%s\r\n", len(val), val)
	args, err := ReadArrayOfBulkStrings(bufio.NewReader(strings.NewReader(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if string(args[1]) != val {
		t.Fatalf("got %q want %q", string(args[1]), val)
	}
}
