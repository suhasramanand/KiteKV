package integration

import (
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kitek/internal/config"
)

// TestE2E_CommandMatrix exercises every supported command over a live TCP server.
func TestE2E_CommandMatrix(t *testing.T) {
	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     128,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		AOFPath:      "",
	}
	ts := startTestServer(t, cfg)
	defer ts.Stop()

	s := newRespSession(t, ts.Addr)

	s.Send("PING")
	s.ExpectPONG()

	s.Send("PING", "hello")
	s.ExpectBulk("hello")

	s.Send("GET", "nonexistent")
	s.ExpectNullBulk()

	s.Send("SET", "k1", "v1")
	s.ExpectOK()

	s.Send("EXISTS", "k1")
	s.ExpectInt(1)

	s.Send("EXISTS", "missing")
	s.ExpectInt(0)

	s.Send("GET", "k1")
	s.ExpectBulk("v1")

	s.Send("TTL", "k1")
	s.ExpectInt(-1)

	s.Send("EXPIRE", "k1", "86400")
	s.ExpectInt(1)

	s.Send("TTL", "k1")
	s.ExpectIntBetween(86300, 86400)

	s.Send("DEL", "k1")
	s.ExpectInt(1)

	s.Send("EXISTS", "k1")
	s.ExpectInt(0)

	s.Send("SET", "a", "1")
	s.ExpectOK()
	s.Send("SET", "b", "2")
	s.ExpectOK()
	s.Send("DEL", "a", "b", "ghost")
	s.ExpectInt(2)

	s.Send("FOOBAR")
	s.ExpectErrorContains("unknown command")
}

// TestE2E_AOFSecondProcess verifies data survives shutdown and reload from AOF (real durability path).
func TestE2E_AOFSecondProcess(t *testing.T) {
	dir := t.TempDir()
	aofPath := filepath.Join(dir, "e2e.aof")

	cfg1 := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     64,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		AOFPath:      aofPath,
		AppendFsync:  config.AppendFsyncAlways,
	}
	ts1 := startTestServer(t, cfg1)
	s1 := newRespSession(t, ts1.Addr)
	s1.Send("SET", "persistkey", "persistval")
	s1.ExpectOK()
	s1.Send("EXPIRE", "persistkey", "99999")
	s1.ExpectInt(1)
	ts1.Stop()

	cfg2 := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     64,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		AOFPath:      aofPath,
		AppendFsync:  config.AppendFsyncAlways,
	}
	ts2 := startTestServer(t, cfg2)
	defer ts2.Stop()

	s2 := newRespSession(t, ts2.Addr)
	s2.Send("GET", "persistkey")
	s2.ExpectBulk("persistval")
	s2.Send("TTL", "persistkey")
	s2.ExpectIntBetween(99900, 99999)
}

// TestE2E_TTLExpiration uses wall-clock expiry (lazy read path).
func TestE2E_TTLExpiration(t *testing.T) {
	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     64,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 10 * time.Second,
		AOFPath:      "",
	}
	ts := startTestServer(t, cfg)
	defer ts.Stop()

	s := newRespSession(t, ts.Addr)
	s.Send("SET", "short", "x")
	s.ExpectOK()
	s.Send("EXPIRE", "short", "1")
	s.ExpectInt(1)
	time.Sleep(1500 * time.Millisecond)
	s.Send("GET", "short")
	s.ExpectNullBulk()
	s.Send("EXISTS", "short")
	s.ExpectInt(0)
}

// TestE2E_ConcurrentClients runs many TCP clients with distinct keys (real concurrency).
func TestE2E_ConcurrentClients(t *testing.T) {
	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     256,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 10 * time.Second,
		AOFPath:      "",
	}
	ts := startTestServer(t, cfg)
	defer ts.Stop()

	const n = 40
	errCh := make(chan error, n)
	for i := 0; i < n; i++ {
		go func(id int) {
			errCh <- tcpSetGetOnce(ts.Addr, id)
		}(i)
	}
	for i := 0; i < n; i++ {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
}

// TestE2E_RedisCLICommandSuite drives the server via redis-cli subprocesses (real external client).
func TestE2E_RedisCLICommandSuite(t *testing.T) {
	cli, err := exec.LookPath("redis-cli")
	if err != nil {
		t.Skip("redis-cli not in PATH")
	}

	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     64,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		AOFPath:      "",
	}
	ts := startTestServer(t, cfg)
	defer ts.Stop()

	host, port, err := net.SplitHostPort(ts.Addr)
	if err != nil {
		t.Fatal(err)
	}
	if host == "" || host == "0.0.0.0" {
		host = "127.0.0.1"
	}
	if strings.Contains(host, ":") && !strings.Contains(host, ".") {
		host = "::1"
	}

	run := func(args ...string) string {
		t.Helper()
		a := append([]string{"-h", host, "-p", port}, args...)
		cmd := exec.Command(cli, a...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("redis-cli %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}

	if got := run("PING"); got != "PONG" {
		t.Fatalf("PING: %q", got)
	}
	if got := run("SET", "rc", "ok"); got != "OK" {
		t.Fatalf("SET: %q", got)
	}
	if got := run("GET", "rc"); got != "ok" {
		t.Fatalf("GET: %q", got)
	}
	if got := run("EXISTS", "rc"); got != "1" {
		t.Fatalf("EXISTS: %q", got)
	}
	if got := run("TTL", "rc"); got != "-1" {
		t.Fatalf("TTL no expiry: %q", got)
	}
	if got := run("EXPIRE", "rc", "600"); got != "1" {
		t.Fatalf("EXPIRE: %q", got)
	}
	if got := run("DEL", "rc"); got != "1" {
		t.Fatalf("DEL: %q", got)
	}
	if got := run("EXISTS", "rc"); got != "0" {
		t.Fatalf("EXISTS after del: %q", got)
	}
}
