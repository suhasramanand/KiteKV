package protocol

import (
	"strconv"
	"sync"
)

var encodeBufPool = sync.Pool{
	New: func() any {
		b := make([]byte, 0, 256)
		return &b
	},
}

// EncodeArrayOfBulkStringsPooled encodes like EncodeArrayOfBulkStrings but reuses a pooled buffer
// for the intermediate grow path; the returned slice is always a new copy safe to retain.
func EncodeArrayOfBulkStringsPooled(parts [][]byte) []byte {
	p := encodeBufPool.Get().(*[]byte)
	buf := (*p)[:0]
	buf = encodeArrayIntoBuf(buf, parts)
	out := make([]byte, len(buf))
	copy(out, buf)
	*p = buf[:0]
	encodeBufPool.Put(p)
	return out
}

func encodeArrayIntoBuf(dst []byte, parts [][]byte) []byte {
	dst = append(dst, '*')
	dst = strconv.AppendInt(dst, int64(len(parts)), 10)
	dst = append(dst, '\r', '\n')
	for _, p := range parts {
		dst = append(dst, '$')
		dst = strconv.AppendInt(dst, int64(len(p)), 10)
		dst = append(dst, '\r', '\n')
		dst = append(dst, p...)
		dst = append(dst, '\r', '\n')
	}
	return dst
}
