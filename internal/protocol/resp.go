package protocol

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// ErrProtocol marks a malformed RESP frame the client cannot recover from on this connection.
var ErrProtocol = errors.New("resp protocol error")

// Limits protect memory and CPU from hostile clients (tune via constants; ADR 0004).
const (
	MaxRESPArrayElements = 1024
	MaxRESPBulkBytes     = 512 << 20 // 512 MiB, aligned with AOF MaxPayload
)

// ReadArrayOfBulkStrings reads one RESP2 array whose elements are all bulk strings (Redis command shape).
func ReadArrayOfBulkStrings(rd *bufio.Reader) ([][]byte, error) {
	b, err := rd.ReadByte()
	if err != nil {
		return nil, err
	}
	if b != '*' {
		return nil, fmt.Errorf("%w: expected '*', got %q", ErrProtocol, b)
	}
	n, err := readIntCRLF(rd)
	if err != nil {
		return nil, err
	}
	if n < 1 {
		return nil, fmt.Errorf("%w: invalid array length %d", ErrProtocol, n)
	}
	if n > MaxRESPArrayElements {
		return nil, fmt.Errorf("%w: array too large %d max %d", ErrProtocol, n, MaxRESPArrayElements)
	}
	out := make([][]byte, 0, n)
	for i := 0; i < n; i++ {
		bs, err := readBulkString(rd)
		if err != nil {
			return nil, err
		}
		if bs == nil {
			return nil, fmt.Errorf("%w: null bulk in command array", ErrProtocol)
		}
		out = append(out, bs)
	}
	return out, nil
}

func readIntCRLF(rd *bufio.Reader) (int, error) {
	line, err := readLine(rd)
	if err != nil {
		return 0, err
	}
	if len(line) == 0 {
		return 0, fmt.Errorf("%w: empty integer line", ErrProtocol)
	}
	v, err := strconv.Atoi(string(line))
	if err != nil {
		return 0, fmt.Errorf("%w: bad integer %q", ErrProtocol, line)
	}
	return v, nil
}

func readBulkString(rd *bufio.Reader) ([]byte, error) {
	b, err := rd.ReadByte()
	if err != nil {
		return nil, err
	}
	if b != '$' {
		return nil, fmt.Errorf("%w: expected '$', got %q", ErrProtocol, b)
	}
	n, err := readIntCRLF(rd)
	if err != nil {
		return nil, err
	}
	if n == -1 {
		return nil, nil
	}
	if n < -1 {
		return nil, fmt.Errorf("%w: invalid bulk length %d", ErrProtocol, n)
	}
	if n > MaxRESPBulkBytes {
		return nil, fmt.Errorf("%w: bulk too large %d max %d", ErrProtocol, n, MaxRESPBulkBytes)
	}
	buf := make([]byte, n+2)
	if _, err := io.ReadFull(rd, buf); err != nil {
		return nil, err
	}
	if buf[n] != '\r' || buf[n+1] != '\n' {
		return nil, fmt.Errorf("%w: bulk CRLF missing", ErrProtocol)
	}
	return buf[:n], nil
}

func readLine(rd *bufio.Reader) ([]byte, error) {
	line, err := rd.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	if len(line) < 2 || line[len(line)-2] != '\r' {
		return nil, fmt.Errorf("%w: line missing CRLF", ErrProtocol)
	}
	return line[:len(line)-2], nil
}
