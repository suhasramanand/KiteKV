package protocol

import (
	"bufio"
	"bytes"
)

// DecodeCommandPayload parses a single RESP2 command array from a byte slice.
func DecodeCommandPayload(payload []byte) ([][]byte, error) {
	return ReadArrayOfBulkStrings(bufio.NewReader(bytes.NewReader(payload)))
}
