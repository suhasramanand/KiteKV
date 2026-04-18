package store

import "time"

// Value is an in-memory string value with optional TTL.
type Value struct {
	Data      string
	ExpiresAt time.Time
	HasExpiry bool
}

func (v Value) expired(now time.Time) bool {
	return v.HasExpiry && !now.Before(v.ExpiresAt)
}
