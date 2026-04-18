package protocol

import "bufio"

// Pre-encoded hot RESP2 replies (avoid fmt and per-op string allocs).
var (
	replyPONG    = []byte("+PONG\r\n")
	replyOK      = []byte("+OK\r\n")
	replyNullBulk = []byte("$-1\r\n")
)

// WritePONG writes +PONG\r\n.
func WritePONG(w *bufio.Writer) error {
	if _, err := w.Write(replyPONG); err != nil {
		return err
	}
	return w.Flush()
}

// WriteOK writes +OK\r\n.
func WriteOK(w *bufio.Writer) error {
	if _, err := w.Write(replyOK); err != nil {
		return err
	}
	return w.Flush()
}

// WriteNullBulkFast writes $-1\r\n.
func WriteNullBulkFast(w *bufio.Writer) error {
	if _, err := w.Write(replyNullBulk); err != nil {
		return err
	}
	return w.Flush()
}
