package persistence

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"kitek/internal/config"
)

const magic = "KTA1"

// MaxPayload is the maximum size of one AOF record payload (RESP command bytes).
const MaxPayload = 512 << 20 // 512 MiB

// AOF implements framed append-only logging per ADR 0005.
type AOF struct {
	path   string
	policy config.AppendFsync

	mu   sync.Mutex
	f    *os.File
	stop chan struct{}
	wg   sync.WaitGroup

	muHook   sync.Mutex
	onAppend func(time.Duration) // optional; called after each Append (wall time)
}

// Open creates or opens an AOF at path.
func Open(path string, policy config.AppendFsync) (*AOF, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	a := &AOF{path: path, policy: policy, f: f, stop: make(chan struct{})}
	if policy == config.AppendFsyncEverysec {
		a.wg.Add(1)
		go a.syncLoop()
	}
	return a, nil
}

func (a *AOF) syncLoop() {
	defer a.wg.Done()
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-a.stop:
			return
		case <-t.C:
			a.mu.Lock()
			if a.f != nil {
				_ = a.f.Sync()
			}
			a.mu.Unlock()
		}
	}
}

// SetAppendHook registers a callback invoked after each Append with total wall time (including fsync when always).
func (a *AOF) SetAppendHook(fn func(time.Duration)) {
	if a == nil {
		return
	}
	a.muHook.Lock()
	a.onAppend = fn
	a.muHook.Unlock()
}

func (a *AOF) fireAppend(d time.Duration) {
	if a == nil {
		return
	}
	a.muHook.Lock()
	fn := a.onAppend
	a.muHook.Unlock()
	if fn != nil {
		fn(d)
	}
}

// Append writes one framed record. payload must be a full RESP command frame.
func (a *AOF) Append(payload []byte) error {
	if a == nil || a.f == nil {
		return nil
	}
	start := time.Now()
	defer func() { a.fireAppend(time.Since(start)) }()

	if len(payload) > MaxPayload {
		return errors.New("aof payload too large")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := a.f.WriteString(magic); err != nil {
		return err
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(payload)))
	if _, err := a.f.Write(hdr[:]); err != nil {
		return err
	}
	if _, err := a.f.Write(payload); err != nil {
		return err
	}
	if a.policy == config.AppendFsyncAlways {
		return a.f.Sync()
	}
	return nil
}

// Close flushes and closes the file.
func (a *AOF) Close() error {
	if a == nil || a.f == nil {
		return nil
	}
	if a.policy == config.AppendFsyncEverysec {
		close(a.stop)
		a.wg.Wait()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	var err error
	if a.policy != config.AppendFsyncAlways {
		err = errors.Join(err, a.f.Sync())
	}
	err = errors.Join(err, a.f.Close())
	a.f = nil
	return err
}

// Reader opens the AOF for replay (read-only).
func OpenRead(path string) (*os.File, error) {
	if path == "" {
		return nil, nil
	}
	return os.Open(path)
}

// ReadNext reads one record from r. Returns io.EOF when no bytes remain at a record boundary.
func ReadNext(r io.Reader) ([]byte, error) {
	var mg [4]byte
	if _, err := io.ReadFull(r, mg[:]); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, io.EOF
		}
		return nil, err
	}
	if string(mg[:]) != magic {
		return nil, errors.New("aof: bad magic or corrupt file")
	}
	var sz [4]byte
	if _, err := io.ReadFull(r, sz[:]); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, io.EOF
		}
		return nil, err
	}
	n := binary.BigEndian.Uint32(sz[:])
	if n > MaxPayload {
		return nil, errors.New("aof: corrupt length")
	}
	if n == 0 {
		return []byte{}, nil
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, io.EOF
		}
		return nil, err
	}
	return buf, nil
}

// ReadNextFromFile reads one framed record at off using ReadAt so a truncated tail does not
// consume a partial header from the underlying file offset (safe crash recovery).
// On success, nextOff is the offset immediately after this record. io.EOF means off is past
// the last complete record (including a partial tail that should be truncated to off).
func ReadNextFromFile(f *os.File, off int64) (payload []byte, nextOff int64, err error) {
	info, err := f.Stat()
	if err != nil {
		return nil, off, err
	}
	size := info.Size()
	if off >= size {
		return nil, off, io.EOF
	}
	if size-off < int64(len(magic)+4) {
		return nil, off, io.EOF
	}
	var mg [4]byte
	if _, err := f.ReadAt(mg[:], off); err != nil {
		return nil, off, err
	}
	if string(mg[:]) != magic {
		return nil, off, fmt.Errorf("aof: bad magic at offset %d", off)
	}
	var szb [4]byte
	if _, err := f.ReadAt(szb[:], off+4); err != nil {
		return nil, off, err
	}
	n := binary.BigEndian.Uint32(szb[:])
	if n > MaxPayload {
		return nil, off, errors.New("aof: corrupt length")
	}
	recEnd := off + int64(len(magic)+4) + int64(n)
	if recEnd > size {
		return nil, off, io.EOF
	}
	if n == 0 {
		return []byte{}, recEnd, nil
	}
	buf := make([]byte, n)
	if _, err := f.ReadAt(buf, off+8); err != nil {
		return nil, off, err
	}
	return buf, recEnd, nil
}
