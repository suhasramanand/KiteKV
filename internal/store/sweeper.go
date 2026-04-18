package store

import (
	"context"
	"time"
)

// StartSweeper periodically removes expired keys until ctx is done.
func (s *Store) StartSweeper(ctx context.Context, every time.Duration) {
	if every <= 0 {
		every = time.Second
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.SweepExpired()
		}
	}
}
