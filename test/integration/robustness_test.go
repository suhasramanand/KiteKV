package integration

import (
	"net"
	"testing"
	"time"

	"kitek/internal/config"
)

func TestClientDisconnectMidBulkString(t *testing.T) {
	t.Parallel()
	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     8,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	}
	ts := startTestServer(t, cfg)
	defer ts.Stop()

	c, err := net.Dial("tcp", ts.Addr)
	if err != nil {
		t.Fatal(err)
	}
	// Start a 2-element array but only send the first bulk string body; then hang up.
	if _, err := c.Write([]byte("*2\r\n$1\r\na\r\n$100\r\n")); err != nil {
		t.Fatal(err)
	}
	_ = c.Close()

	// Server should still accept new connections.
	time.Sleep(20 * time.Millisecond)
	c2, err := net.Dial("tcp", ts.Addr)
	if err != nil {
		t.Fatalf("server dead after partial client: %v", err)
	}
	_ = c2.Close()
}

func TestGracefulShutdownStopsListen(t *testing.T) {
	t.Parallel()
	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     8,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
	}
	ts := startTestServer(t, cfg)
	addr := ts.Addr
	ts.Stop()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.Dial("tcp", addr)
		if err != nil {
			return
		}
		_ = c.Close()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("listener still accepting after shutdown")
}
