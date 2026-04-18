package integration

import (
	"context"
	"io"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	"kitek/internal/config"
	"kitek/internal/server"
)

// BenchmarkTCP_SetGet measures TCP loopback through the real server stack (one SET + one GET per iteration).
func BenchmarkTCP_SetGet(b *testing.B) {
	cfg := config.Config{
		Addr:         "127.0.0.1:0",
		MaxConns:     256,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		AOFPath:      "",
	}
	srv, err := server.New(cfg)
	if err != nil {
		b.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = srv.Run(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	addr := srv.Addr().String()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.Dial("tcp", addr)
		if err == nil {
			_ = c.Close()
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := tcpSetGetOnce(addr, 0); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	cancel()
	wg.Wait()
}
