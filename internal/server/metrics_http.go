package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// startMetricsServer runs an HTTP /metrics scrape endpoint until ctx is cancelled.
func (s *Server) startMetricsServer(ctx context.Context, log *slog.Logger) {
	if s.cfg.MetricsAddr == "" {
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		var keyCount int64
		if s.store != nil {
			keyCount = int64(s.store.Len())
		}
		s.metrics.WritePrometheus(w, keyCount)
	})
	srv := &http.Server{
		Addr:              s.cfg.MetricsAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shCtx); err != nil && log != nil {
			log.Warn("metrics server shutdown", "err", err)
		}
	}()
	go func() {
		if log != nil {
			log.Info("metrics listening", "addr", s.cfg.MetricsAddr)
		}
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			if log != nil {
				log.Error("metrics server", "err", err)
			}
		}
	}()
}
