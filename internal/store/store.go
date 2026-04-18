package store

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"kitek/internal/metrics"
	"kitek/internal/persistence"
	"kitek/internal/protocol"
)

// Store is a RESP-command backed key-value store with TTL.
type Store struct {
	mu        sync.RWMutex
	data      map[string]Value
	aof       *persistence.AOF
	replaying atomic.Bool
	obs       *metrics.Counters // optional; set via SetMetrics
	maxKeys   atomic.Int32      // 0 = unlimited; SET may evict another key (allkeys-random)
}

// New returns an empty store. aof may be nil.
func New(aof *persistence.AOF) *Store {
	return &Store{
		data: make(map[string]Value),
		aof:  aof,
	}
}

// Replay applies all records from r until io.EOF.
func (s *Store) Replay(r io.Reader) error {
	if r == nil {
		return nil
	}
	s.replaying.Store(true)
	defer s.replaying.Store(false)

	for {
		payload, err := persistence.ReadNext(r)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		args, err := protocol.DecodeCommandPayload(payload)
		if err != nil {
			return err
		}
		if err := s.applyReplay(args); err != nil {
			return err
		}
	}
}

// ReplayPath replays a file-backed AOF using offset-based reads, truncates an incomplete tail
// record in place, and skips frames whose bytes are not a decodable RESP command.
func (s *Store) ReplayPath(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	var off int64
	for {
		payload, next, err := persistence.ReadNextFromFile(f, off)
		if errors.Is(err, io.EOF) {
			if terr := f.Truncate(off); terr != nil {
				return terr
			}
			return nil
		}
		if err != nil {
			return err
		}
		args, derr := protocol.DecodeCommandPayload(payload)
		if derr != nil {
			off = next
			continue
		}
		if err := s.applyReplay(args); err != nil {
			return err
		}
		off = next
	}
}

func (s *Store) loggingEnabled() bool {
	return s.aof != nil && !s.replaying.Load()
}

// SetMetrics wires optional observability counters (nil-safe).
func (s *Store) SetMetrics(m *metrics.Counters) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.obs = m
}

// SetMaxKeys sets a soft capacity (0 = unlimited). When at capacity, SET on a new key evicts
// one existing key (map iteration order) and logs DEL to the AOF when persistence is enabled.
func (s *Store) SetMaxKeys(n int) {
	if n < 0 {
		n = 0
	}
	s.maxKeys.Store(int32(n))
}

func (s *Store) noteExpired(n uint64) {
	if s.obs != nil {
		s.obs.AddKeysExpired(n)
	}
}

func (s *Store) noteEvicted(n uint64) {
	if s.obs != nil {
		s.obs.AddKeysEvicted(n)
	}
}

// Len returns the number of keys in the map (including not-yet-swept expired keys).
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

// applyReplay executes a command during AOF replay (no further logging).
func (s *Store) applyReplay(args [][]byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(args) == 0 {
		return nil
	}
	cmd := strings.ToUpper(string(args[0]))
	switch cmd {
	case "SET":
		if len(args) != 3 {
			return nil
		}
		s.setLocked(string(args[1]), string(args[2]), false, time.Time{})
	case "DEL":
		for _, k := range args[1:] {
			delete(s.data, string(k))
		}
	case "EXPIRE":
		if len(args) != 3 {
			return nil
		}
		secs, err := strconv.Atoi(string(args[2]))
		if err != nil || secs <= 0 {
			return nil
		}
		key := string(args[1])
		if v, ok := s.data[key]; ok {
			v.HasExpiry = true
			v.ExpiresAt = time.Now().Add(time.Duration(secs) * time.Second)
			s.data[key] = v
		}
	default:
	}
	return nil
}

func (s *Store) setLocked(key, val string, exp bool, at time.Time) {
	v := Value{Data: val, HasExpiry: exp, ExpiresAt: at}
	s.data[key] = v
}

// maybeEvictForNewKeyLocked drops one other key if max-keys is enabled and the store is full.
// Caller must hold s.mu (write lock).
func (s *Store) maybeEvictForNewKeyLocked(newKey string) {
	mk := int(s.maxKeys.Load())
	if mk <= 0 {
		return
	}
	if _, exists := s.data[newKey]; exists {
		return
	}
	if len(s.data) < mk {
		return
	}
	for k := range s.data {
		if k == newKey {
			continue
		}
		delete(s.data, k)
		s.noteEvicted(1)
		if s.loggingEnabled() {
			_ = s.aof.Append(protocol.EncodeArrayOfBulkStringsPooled([][]byte{[]byte("DEL"), []byte(k)}))
		}
		break
	}
}

// Handle executes one command and writes the RESP reply to w.
func (s *Store) Handle(args [][]byte, w *bufio.Writer) error {
	if len(args) == 0 {
		return protocol.WriteError(w, "empty command")
	}
	cmd := strings.ToUpper(string(args[0]))
	switch cmd {
	case "PING":
		return s.handlePing(args, w)
	case "SET":
		return s.handleSet(args, w)
	case "GET":
		return s.handleGet(args, w)
	case "DEL":
		return s.handleDel(args, w)
	case "EXISTS":
		return s.handleExists(args, w)
	case "EXPIRE":
		return s.handleExpire(args, w)
	case "TTL":
		return s.handleTTL(args, w)
	default:
		return protocol.WriteError(w, "unknown command '"+cmd+"'")
	}
}

func (s *Store) handlePing(args [][]byte, w *bufio.Writer) error {
	switch len(args) {
	case 1:
		return protocol.WritePONG(w)
	case 2:
		return protocol.WriteBulkString(w, args[1])
	default:
		return protocol.WriteError(w, "wrong number of arguments for 'ping' command")
	}
}

func (s *Store) handleSet(args [][]byte, w *bufio.Writer) error {
	if len(args) != 3 {
		return protocol.WriteError(w, "wrong number of arguments for 'set' command")
	}
	key, val := string(args[1]), string(args[2])

	s.mu.Lock()
	s.maybeEvictForNewKeyLocked(key)
	s.setLocked(key, val, false, time.Time{})
	var logErr error
	if s.loggingEnabled() {
		logErr = s.aof.Append(protocol.EncodeArrayOfBulkStringsPooled([][]byte{[]byte("SET"), args[1], args[2]}))
	}
	s.mu.Unlock()
	if logErr != nil {
		return protocol.WriteError(w, logErr.Error())
	}
	return protocol.WriteOK(w)
}

func (s *Store) purgeExpiredLocked(key string, now time.Time) {
	v, ok := s.data[key]
	if !ok {
		return
	}
	if v.expired(now) {
		delete(s.data, key)
		s.noteExpired(1)
	}
}

func (s *Store) handleGet(args [][]byte, w *bufio.Writer) error {
	if len(args) != 2 {
		return protocol.WriteError(w, "wrong number of arguments for 'get' command")
	}
	key := string(args[1])
	now := time.Now()

	s.mu.RLock()
	v, ok := s.data[key]
	if !ok {
		s.mu.RUnlock()
		return protocol.WriteNullBulkFast(w)
	}
	if v.expired(now) {
		s.mu.RUnlock()
		s.mu.Lock()
		s.purgeExpiredLocked(key, now)
		s.mu.Unlock()
		return protocol.WriteNullBulkFast(w)
	}
	out := v.Data
	s.mu.RUnlock()
	return protocol.WriteBulkString(w, []byte(out))
}

func (s *Store) handleDel(args [][]byte, w *bufio.Writer) error {
	if len(args) < 2 {
		return protocol.WriteError(w, "wrong number of arguments for 'del' command")
	}
	now := time.Now()
	var deleted int64

	s.mu.Lock()
	for _, kb := range args[1:] {
		key := string(kb)
		v, ok := s.data[key]
		if !ok {
			continue
		}
		if v.expired(now) {
			delete(s.data, key)
			s.noteExpired(1)
			continue
		}
		delete(s.data, key)
		deleted++
	}
	var logErr error
	if deleted > 0 && s.loggingEnabled() {
		payload := protocol.EncodeArrayOfBulkStringsPooled(append([][]byte{[]byte("DEL")}, args[1:]...))
		logErr = s.aof.Append(payload)
	}
	s.mu.Unlock()
	if logErr != nil {
		return protocol.WriteError(w, logErr.Error())
	}
	return protocol.WriteInteger(w, deleted)
}

func (s *Store) handleExists(args [][]byte, w *bufio.Writer) error {
	if len(args) != 2 {
		return protocol.WriteError(w, "wrong number of arguments for 'exists' command")
	}
	key := string(args[1])
	now := time.Now()

	s.mu.RLock()
	v, ok := s.data[key]
	if !ok {
		s.mu.RUnlock()
		return protocol.WriteInteger(w, 0)
	}
	if v.expired(now) {
		s.mu.RUnlock()
		s.mu.Lock()
		s.purgeExpiredLocked(key, now)
		s.mu.Unlock()
		return protocol.WriteInteger(w, 0)
	}
	s.mu.RUnlock()
	return protocol.WriteInteger(w, 1)
}

func (s *Store) handleExpire(args [][]byte, w *bufio.Writer) error {
	if len(args) != 3 {
		return protocol.WriteError(w, "wrong number of arguments for 'expire' command")
	}
	secs, err := strconv.Atoi(string(args[2]))
	if err != nil || secs <= 0 {
		return protocol.WriteError(w, "value is not an integer or out of range")
	}
	key := string(args[1])
	now := time.Now()

	s.mu.Lock()
	v, ok := s.data[key]
	if !ok {
		s.mu.Unlock()
		return protocol.WriteInteger(w, 0)
	}
	if v.expired(now) {
		delete(s.data, key)
		s.noteExpired(1)
		s.mu.Unlock()
		return protocol.WriteInteger(w, 0)
	}
	v.HasExpiry = true
	v.ExpiresAt = now.Add(time.Duration(secs) * time.Second)
	s.data[key] = v
	var logErr error
	if s.loggingEnabled() {
		logErr = s.aof.Append(protocol.EncodeArrayOfBulkStringsPooled([][]byte{[]byte("EXPIRE"), args[1], args[2]}))
	}
	s.mu.Unlock()
	if logErr != nil {
		return protocol.WriteError(w, logErr.Error())
	}
	return protocol.WriteInteger(w, 1)
}

func (s *Store) handleTTL(args [][]byte, w *bufio.Writer) error {
	if len(args) != 2 {
		return protocol.WriteError(w, "wrong number of arguments for 'ttl' command")
	}
	key := string(args[1])
	now := time.Now()

	s.mu.RLock()
	v, ok := s.data[key]
	if !ok {
		s.mu.RUnlock()
		return protocol.WriteInteger(w, -2)
	}
	if v.expired(now) {
		s.mu.RUnlock()
		s.mu.Lock()
		s.purgeExpiredLocked(key, now)
		s.mu.Unlock()
		return protocol.WriteInteger(w, -2)
	}
	if !v.HasExpiry {
		s.mu.RUnlock()
		return protocol.WriteInteger(w, -1)
	}
	rem := int64(v.ExpiresAt.Sub(now).Seconds())
	if rem < 0 {
		rem = 0
	}
	s.mu.RUnlock()
	return protocol.WriteInteger(w, rem)
}

// SweepExpired removes expired keys in one full scan (caller should not hold locks).
func (s *Store) SweepExpired() int {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for k, v := range s.data {
		if v.expired(now) {
			delete(s.data, k)
			n++
		}
	}
	if n > 0 {
		s.noteExpired(uint64(n))
	}
	return n
}

// DebugDump returns a snapshot for tests (not for production).
func (s *Store) DebugDump() map[string]Value {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]Value, len(s.data))
	for k, v := range s.data {
		out[k] = v
	}
	return out
}

// WriteSnapshot writes key=value lines for debugging tests.
func (s *Store) WriteSnapshot(buf *bytes.Buffer) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for k, v := range s.data {
		buf.WriteString(k)
		buf.WriteByte('=')
		buf.WriteString(v.Data)
		buf.WriteByte('\n')
	}
}
