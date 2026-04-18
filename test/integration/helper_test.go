package integration

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"kitek/internal/config"
	"kitek/internal/protocol"
	"kitek/internal/server"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
}

// testServer runs kitekvd in-process for black-box tests.
type testServer struct {
	t   *testing.T
	srv *server.Server
	ctx context.Context
	cancel context.CancelFunc
	wg  sync.WaitGroup
	Addr string
}

func startTestServer(t *testing.T, cfg config.Config) *testServer {
	t.Helper()
	srv, err := server.New(cfg)
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ts := &testServer{t: t, srv: srv, ctx: ctx, cancel: cancel, Addr: srv.Addr().String()}
	ts.wg.Add(1)
	go func() {
		defer ts.wg.Done()
		_ = srv.Run(ctx, testLogger())
	}()
	waitTCPReady(t, srv.Addr().String(), 5*time.Second)
	return ts
}

func (ts *testServer) Stop() {
	ts.t.Helper()
	ts.cancel()
	ts.wg.Wait()
}

func waitTCPReady(t *testing.T, addr string, deadline time.Duration) {
	t.Helper()
	dead := time.Now().Add(deadline)
	for time.Now().Before(dead) {
		c, err := net.Dial("tcp", addr)
		if err == nil {
			_ = c.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("tcp not ready: %s", addr)
}

// respSession speaks raw RESP over one connection.
type respSession struct {
	t  *testing.T
	br *bufio.Reader
	bw *bufio.Writer
}

func newRespSession(t *testing.T, addr string) *respSession {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return &respSession{t: t, br: bufio.NewReader(c), bw: bufio.NewWriter(c)}
}

func (s *respSession) Send(parts ...string) {
	s.t.Helper()
	args := make([][]byte, len(parts))
	for i := range parts {
		args[i] = []byte(parts[i])
	}
	if _, err := s.bw.Write(protocol.EncodeArrayOfBulkStrings(args)); err != nil {
		s.t.Fatal(err)
	}
	if err := s.bw.Flush(); err != nil {
		s.t.Fatal(err)
	}
}

func (s *respSession) ExpectSimple(want string) {
	s.t.Helper()
	got := readLine(s.t, s.br)
	wantLine := "+" + want + "\r\n"
	if got != wantLine {
		s.t.Fatalf("simple string: want %q got %q", wantLine, got)
	}
}

func (s *respSession) ExpectOK() { s.ExpectSimple("OK") }

func (s *respSession) ExpectPONG() { s.ExpectSimple("PONG") }

func (s *respSession) ExpectBulk(want string) {
	s.t.Helper()
	got := readBulkString(s.t, s.br)
	if got != want {
		s.t.Fatalf("bulk: want %q got %q", want, got)
	}
}

func (s *respSession) ExpectNullBulk() {
	s.t.Helper()
	line := readLine(s.t, s.br)
	if line != "$-1\r\n" {
		s.t.Fatalf("null bulk: want $-1 got %q", line)
	}
}

func (s *respSession) ExpectInt(want int64) {
	s.t.Helper()
	line := readLine(s.t, s.br)
	if len(line) < 2 || line[0] != ':' {
		s.t.Fatalf("integer reply: got %q", line)
	}
	n, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, ":")), 10, 64)
	if err != nil {
		s.t.Fatal(err)
	}
	if n != want {
		s.t.Fatalf("integer: want %d got %d", want, n)
	}
}

func (s *respSession) ExpectErrorContains(sub string) {
	s.t.Helper()
	line := readLine(s.t, s.br)
	if !strings.HasPrefix(line, "-") {
		s.t.Fatalf("error reply: got %q", line)
	}
	if !strings.Contains(line, sub) {
		s.t.Fatalf("error %q should contain %q", line, sub)
	}
}

func (s *respSession) ExpectIntBetween(min, max int64) {
	s.t.Helper()
	n := readIntegerLine(s.t, s.br)
	if n < min || n > max {
		s.t.Fatalf("integer: want in [%d,%d] got %d", min, max, n)
	}
}

func readIntegerLine(t *testing.T, br *bufio.Reader) int64 {
	t.Helper()
	line := readLine(t, br)
	if len(line) < 2 || line[0] != ':' {
		t.Fatalf("expected integer, got %q", line)
	}
	n, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, ":")), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// tcpSetGetOnce opens one connection, SETs and GETs key ckey_<id> (for concurrent tests; no *testing.T in workers).
func tcpSetGetOnce(addr string, id int) error {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer c.Close()
	br := bufio.NewReader(c)
	bw := bufio.NewWriter(c)
	key := fmt.Sprintf("ckey_%d", id)
	val := fmt.Sprintf("cval_%d", id)
	args := [][]byte{[]byte("SET"), []byte(key), []byte(val)}
	if _, err := bw.Write(protocol.EncodeArrayOfBulkStrings(args)); err != nil {
		return err
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	line, err := br.ReadString('\n')
	if err != nil {
		return err
	}
	if line != "+OK\r\n" {
		return fmt.Errorf("SET: want +OK got %q", line)
	}
	args = [][]byte{[]byte("GET"), []byte(key)}
	if _, err := bw.Write(protocol.EncodeArrayOfBulkStrings(args)); err != nil {
		return err
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	got, err := readBulkReply(br)
	if err != nil {
		return err
	}
	if got != val {
		return fmt.Errorf("GET: want %q got %q", val, got)
	}
	return nil
}

func readBulkReply(br *bufio.Reader) (string, error) {
	line, err := br.ReadString('\n')
	if err != nil {
		return "", err
	}
	if len(line) < 2 || line[0] != '$' {
		return "", fmt.Errorf("bulk header: %q", line)
	}
	n, err := strconv.Atoi(strings.TrimSpace(line[1:]))
	if err != nil || n < 0 {
		return "", fmt.Errorf("bulk len: %q", line)
	}
	buf := make([]byte, n+2)
	if _, err := br.Read(buf); err != nil {
		return "", err
	}
	return string(buf[:n]), nil
}
