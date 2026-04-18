package protocol

import (
	"bufio"
	"fmt"
)

// WriteSimpleString writes a RESP2 simple string (+...\r\n).
func WriteSimpleString(w *bufio.Writer, s string) error {
	if _, err := fmt.Fprintf(w, "+%s\r\n", s); err != nil {
		return err
	}
	return w.Flush()
}

// WriteError writes a RESP2 simple error (-...\r\n).
func WriteError(w *bufio.Writer, msg string) error {
	if _, err := fmt.Fprintf(w, "-ERR %s\r\n", msg); err != nil {
		return err
	}
	return w.Flush()
}

// WriteInteger writes a RESP2 integer (:n\r\n).
func WriteInteger(w *bufio.Writer, n int64) error {
	if _, err := fmt.Fprintf(w, ":%d\r\n", n); err != nil {
		return err
	}
	return w.Flush()
}

// WriteBulkString writes a RESP2 bulk string.
func WriteBulkString(w *bufio.Writer, b []byte) error {
	if _, err := fmt.Fprintf(w, "$%d\r\n", len(b)); err != nil {
		return err
	}
	if _, err := w.Write(b); err != nil {
		return err
	}
	if _, err := w.WriteString("\r\n"); err != nil {
		return err
	}
	return w.Flush()
}

// WriteNullBulk writes a null bulk string ($-1\r\n).
func WriteNullBulk(w *bufio.Writer) error {
	return WriteNullBulkFast(w)
}

// EncodeArrayOfBulkStrings encodes a RESP2 array of bulk strings (no implicit flush).
func EncodeArrayOfBulkStrings(parts [][]byte) []byte {
	return encodeArrayIntoBuf(nil, parts)
}
