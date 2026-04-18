package store

import "kitek/internal/persistence"

// SetAOF attaches the append-only log after replay (may be nil).
func (s *Store) SetAOF(a *persistence.AOF) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.aof = a
}
