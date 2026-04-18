package integration

import (
	"bufio"
	"context"
	"net"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"kitek/internal/config"
	"kitek/internal/protocol"
	"kitek/internal/server"
)

func readLine(t *testing.T, br *bufio.Reader) string {
	t.Helper()
	s, err := br.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func readBulkString(t *testing.T, br *bufio.Reader) string {
	t.Helper()
	line := readLine(t, br)
	if len(line) < 2 || line[0] != '$' {
		t.Fatalf("expected bulk header, got %q", line)
	}
	n, err := strconv.Atoi(strings.TrimSpace(line[1:]))
	if err != nil {
		t.Fatal(err)
	}
	if n < 0 {
		t.Fatalf("null bulk")
	}
	buf := make([]byte, n+2)
	if _, err := br.Read(buf); err != nil {
		t.Fatal(err)
	}
	return string(buf[:n])
}

func TestServerPingSetGet(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	aof := filepath.Join(dir, "t.aof")

	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     64,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		AOFPath:      aof,
		AppendFsync:  config.AppendFsyncAlways,
	}

	srv, err := server.New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		_ = srv.Run(ctx, testLogger())
	}()

	var c net.Conn
	for i := 0; i < 50; i++ {
		c, err = net.Dial("tcp", srv.Addr().String())
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c.Close()

	br := bufio.NewReader(c)
	bw := bufio.NewWriter(c)

	send := func(parts ...string) error {
		args := make([][]byte, len(parts))
		for i := range parts {
			args[i] = []byte(parts[i])
		}
		if _, err := bw.Write(protocol.EncodeArrayOfBulkStrings(args)); err != nil {
			return err
		}
		return bw.Flush()
	}

	if err := send("PING"); err != nil {
		t.Fatal(err)
	}
	if got := readLine(t, br); got != "+PONG\r\n" {
		t.Fatalf("PING: %q", got)
	}

	if err := send("SET", "hello", "world"); err != nil {
		t.Fatal(err)
	}
	if got := readLine(t, br); got != "+OK\r\n" {
		t.Fatalf("SET: %q", got)
	}

	if err := send("GET", "hello"); err != nil {
		t.Fatal(err)
	}
	if got := readBulkString(t, br); got != "world" {
		t.Fatalf("GET body: %q", got)
	}

	cancel()
	_ = c.Close()
}

func TestServerSetGetNewlineValue(t *testing.T) {
	t.Parallel()
	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     64,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		AOFPath:      "",
	}

	srv, err := server.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = srv.Run(ctx, testLogger()) }()

	c, err := net.Dial("tcp", srv.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	br := bufio.NewReader(c)
	bw := bufio.NewWriter(c)

	val := "a\nb\nc"
	cmd := protocol.EncodeArrayOfBulkStrings([][]byte{[]byte("SET"), []byte("k"), []byte(val)})
	if _, err := bw.Write(cmd); err != nil {
		t.Fatal(err)
	}
	if err := bw.Flush(); err != nil {
		t.Fatal(err)
	}
	if got := readLine(t, br); got != "+OK\r\n" {
		t.Fatalf("SET: %q", got)
	}

	if _, err := bw.Write(protocol.EncodeArrayOfBulkStrings([][]byte{[]byte("GET"), []byte("k")})); err != nil {
		t.Fatal(err)
	}
	if err := bw.Flush(); err != nil {
		t.Fatal(err)
	}
	if got := readBulkString(t, br); got != val {
		t.Fatalf("GET: %q want %q", got, val)
	}

	cancel()
}

func TestWithRedisCLIIfInstalled(t *testing.T) {
	cli, err := exec.LookPath("redis-cli")
	if err != nil {
		t.Skip("redis-cli not in PATH")
	}

	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     64,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		AOFPath:      "",
	}
	srv, err := server.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = srv.Run(ctx, testLogger()) }()

	addr := srv.Addr().String()
	var host, port string
	for i := 0; i < 50; i++ {
		if c, err := net.Dial(srv.Addr().Network(), addr); err == nil {
			_ = c.Close()
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	var errHP error
	host, port, errHP = net.SplitHostPort(addr)
	if errHP != nil {
		t.Fatal(errHP)
	}
	if strings.Contains(host, ":") && !strings.Contains(host, ".") {
		host = "::1"
	} else if host == "" || host == "0.0.0.0" {
		host = "127.0.0.1"
	}
	cmd := exec.Command(cli, "-h", host, "-p", port, "PING")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("redis-cli: %v: %s", err, out)
	}
	if strings.TrimSpace(string(out)) != "PONG" {
		t.Fatalf("unexpected PING output: %q", out)
	}

	cancel()
}
