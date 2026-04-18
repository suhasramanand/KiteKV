package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"sync"
	"time"

	"kitek/internal/config"
	"kitek/internal/metrics"
	"kitek/internal/persistence"
	"kitek/internal/store"
)

// Server is the TCP front-end for KiteKV.
type Server struct {
	cfg     config.Config
	ln      net.Listener
	store   *store.Store
	aof     *persistence.AOF
	metrics *metrics.Counters

	sem chan struct{}

	wg sync.WaitGroup
}

// New constructs a server: replays AOF if present, then opens the writer.
func New(cfg config.Config) (*Server, error) {
	mc := metrics.NewCounters()
	st := store.New(nil)

	if cfg.AOFPath != "" {
		if _, err := os.Stat(cfg.AOFPath); err == nil {
			if err := st.ReplayPath(cfg.AOFPath); err != nil {
				return nil, err
			}
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}

	aof, err := persistence.Open(cfg.AOFPath, cfg.AppendFsync)
	if err != nil {
		return nil, err
	}
	if aof != nil {
		aof.SetAppendHook(func(d time.Duration) { mc.ObserveAOFAppend(d) })
	}
	st.SetAOF(aof)
	st.SetMetrics(mc)
	st.SetMaxKeys(cfg.MaxKeys)

	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		_ = aof.Close()
		return nil, err
	}

	sem := make(chan struct{}, cfg.MaxConns)
	return &Server{
		cfg:     cfg,
		ln:      ln,
		store:   st,
		aof:     aof,
		metrics: mc,
		sem:     sem,
	}, nil
}

// Addr returns the bound listen address.
func (s *Server) Addr() net.Addr { return s.ln.Addr() }

// Store exposes the backing store for tests.
func (s *Server) Store() *store.Store { return s.store }

// Run accepts connections until ctx is cancelled, then shuts down gracefully.
func (s *Server) Run(ctx context.Context, log *slog.Logger) error {
	s.startMetricsServer(ctx, log)

	sweepCtx, cancelSweep := context.WithCancel(context.Background())
	defer cancelSweep()
	go s.store.StartSweeper(sweepCtx, time.Second)

	go func() {
		<-ctx.Done()
		_ = s.ln.Close()
	}()

	err := s.acceptLoop()
	cancelSweep()

	if err != nil && !errors.Is(err, net.ErrClosed) && log != nil {
		log.Warn("accept loop", "err", err)
	}

	s.wg.Wait()

	if s.aof != nil {
		if err := s.aof.Close(); err != nil && log != nil {
			log.Warn("aof close", "err", err)
		}
	}
	return nil
}

func (s *Server) acceptLoop() error {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return err
			}
			return err
		}

		if tcp, ok := conn.(*net.TCPConn); ok {
			_ = tcp.SetKeepAlive(true)
			_ = tcp.SetNoDelay(true)
		}

		select {
		case s.sem <- struct{}{}:
			s.metrics.ConnectionsAccepted.Add(1)
			s.wg.Add(1)
			go func(c net.Conn) {
				defer func() {
					<-s.sem
					s.wg.Done()
				}()
				cc := &countingConn{Conn: c, mc: s.metrics}
				handleConn(cc, s.cfg.ReadTimeout, s.cfg.WriteTimeout, s.store, s.metrics)
			}(conn)
		default:
			_ = conn.Close()
		}
	}
}
