package server

import (
	"net"

	"kitek/internal/metrics"
)

// countingConn wraps a net.Conn to count bytes read/written for /metrics.
type countingConn struct {
	net.Conn
	mc *metrics.Counters
}

func (c *countingConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	if c.mc != nil && n > 0 {
		c.mc.AddBytesRead(uint64(n))
	}
	return n, err
}

func (c *countingConn) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	if c.mc != nil && n > 0 {
		c.mc.AddBytesWritten(uint64(n))
	}
	return n, err
}
