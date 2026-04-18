package store

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"kitek/internal/config"
	"kitek/internal/persistence"
)

func TestSetGetDel(t *testing.T) {
	t.Parallel()
	st := New(nil)
	var w bytes.Buffer
	bw := bufio.NewWriter(&w)
	if err := st.Handle([][]byte{[]byte("SET"), []byte("k"), []byte("v")}, bw); err != nil {
		t.Fatal(err)
	}
	w.Reset()
	if err := st.Handle([][]byte{[]byte("GET"), []byte("k")}, bufio.NewWriter(&w)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(w.Bytes(), []byte("$1\r\nv\r\n")) {
		t.Fatalf("GET reply %q", w.String())
	}
}

func TestExpireTTL(t *testing.T) {
	t.Parallel()
	st := New(nil)
	bw := bufio.NewWriter(&bytes.Buffer{})
	_ = st.Handle([][]byte{[]byte("SET"), []byte("k"), []byte("v")}, bw)
	var buf bytes.Buffer
	bw = bufio.NewWriter(&buf)
	if err := st.Handle([][]byte{[]byte("EXPIRE"), []byte("k"), []byte("60")}, bw); err != nil {
		t.Fatal(err)
	}
	buf.Reset()
	bw = bufio.NewWriter(&buf)
	if err := st.Handle([][]byte{[]byte("TTL"), []byte("k")}, bw); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte(":")) {
		t.Fatalf("expected integer reply got %q", buf.String())
	}
}

func TestLazyExpiry(t *testing.T) {
	t.Parallel()
	st := New(nil)
	st.mu.Lock()
	st.setLocked("k", "v", true, time.Now().Add(-time.Second))
	st.mu.Unlock()

	var buf bytes.Buffer
	bw := bufio.NewWriter(&buf)
	if err := st.Handle([][]byte{[]byte("GET"), []byte("k")}, bw); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("$-1")) {
		t.Fatalf("want null bulk got %q", buf.String())
	}
}

func TestConcurrentSetGet(t *testing.T) {
	t.Parallel()
	st := New(nil)
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := []byte("k")
			val := []byte("v")
			var w bytes.Buffer
			bw := bufio.NewWriter(&w)
			_ = st.Handle([][]byte{[]byte("SET"), key, val}, bw)
			w.Reset()
			bw = bufio.NewWriter(&w)
			_ = st.Handle([][]byte{[]byte("GET"), key}, bw)
		}(i)
	}
	wg.Wait()
}

func TestAOFReplay(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "db.aof")

	a1, err := persistence.Open(path, config.AppendFsyncAlways)
	if err != nil {
		t.Fatal(err)
	}
	st1 := New(a1)
	var w bytes.Buffer
	bw := bufio.NewWriter(&w)
	if err := st1.Handle([][]byte{[]byte("SET"), []byte("a"), []byte("1")}, bw); err != nil {
		t.Fatal(err)
	}
	if err := st1.Handle([][]byte{[]byte("EXPIRE"), []byte("a"), []byte("3600")}, bw); err != nil {
		t.Fatal(err)
	}
	if err := a1.Close(); err != nil {
		t.Fatal(err)
	}

	st2 := New(nil)
	if err := st2.ReplayPath(path); err != nil {
		t.Fatal(err)
	}

	w.Reset()
	bw = bufio.NewWriter(&w)
	if err := st2.Handle([][]byte{[]byte("GET"), []byte("a")}, bw); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(w.Bytes(), []byte("$1\r\n1\r\n")) {
		t.Fatalf("after replay GET %q", w.String())
	}
}

func TestMaxKeysEviction(t *testing.T) {
	t.Parallel()
	st := New(nil)
	st.SetMaxKeys(2)
	bw := bufio.NewWriter(&bytes.Buffer{})
	if err := st.Handle([][]byte{[]byte("SET"), []byte("a"), []byte("1")}, bw); err != nil {
		t.Fatal(err)
	}
	if err := st.Handle([][]byte{[]byte("SET"), []byte("b"), []byte("2")}, bw); err != nil {
		t.Fatal(err)
	}
	if err := st.Handle([][]byte{[]byte("SET"), []byte("c"), []byte("3")}, bw); err != nil {
		t.Fatal(err)
	}
	if st.Len() != 2 {
		t.Fatalf("len want 2 got %d dump=%v", st.Len(), st.DebugDump())
	}
	var buf bytes.Buffer
	bw = bufio.NewWriter(&buf)
	if err := st.Handle([][]byte{[]byte("GET"), []byte("c")}, bw); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("$1\r\n3\r\n")) {
		t.Fatalf("GET c: %q", buf.String())
	}
}

func TestExpireMissingKey(t *testing.T) {
	t.Parallel()
	st := New(nil)
	var buf bytes.Buffer
	bw := bufio.NewWriter(&buf)
	if err := st.Handle([][]byte{[]byte("EXPIRE"), []byte("nope"), []byte("10")}, bw); err != nil {
		t.Fatal(err)
	}
	if err := bw.Flush(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf.Bytes(), []byte(":0")) {
		t.Fatalf("EXPIRE on missing key should return 0, got %q", buf.String())
	}
}

func TestReplayPathTruncatesPartialTail(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "tail.aof")

	a1, err := persistence.Open(path, config.AppendFsyncAlways)
	if err != nil {
		t.Fatal(err)
	}
	st1 := New(a1)
	bw := bufio.NewWriter(&bytes.Buffer{})
	if err := st1.Handle([][]byte{[]byte("SET"), []byte("k"), []byte("ok")}, bw); err != nil {
		t.Fatal(err)
	}
	if err := a1.Close(); err != nil {
		t.Fatal(err)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("KTA1"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte{0, 0}); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	st2 := New(nil)
	if err := st2.ReplayPath(path); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Size() == 0 {
		t.Fatal("expected non-empty AOF after truncate")
	}

	var buf bytes.Buffer
	bw = bufio.NewWriter(&buf)
	if err := st2.Handle([][]byte{[]byte("GET"), []byte("k")}, bw); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("$2\r\nok\r\n")) {
		t.Fatalf("GET after tail replay %q", buf.String())
	}
}

func TestReplayPathSkipsUndecodableFrame(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "badframe.aof")

	a1, err := persistence.Open(path, config.AppendFsyncAlways)
	if err != nil {
		t.Fatal(err)
	}
	st1 := New(a1)
	bw := bufio.NewWriter(&bytes.Buffer{})
	if err := st1.Handle([][]byte{[]byte("SET"), []byte("a"), []byte("1")}, bw); err != nil {
		t.Fatal(err)
	}
	if err := a1.Close(); err != nil {
		t.Fatal(err)
	}

	// Valid magic + length 3 + payload that is not a RESP command array.
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("KTA1"); err != nil {
		t.Fatal(err)
	}
	var sz [4]byte
	binary.BigEndian.PutUint32(sz[:], 3)
	if _, err := f.Write(sz[:]); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("@@@")); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	st2 := New(nil)
	if err := st2.ReplayPath(path); err != nil {
		t.Fatal(err)
	}
	var buf2 bytes.Buffer
	bw2 := bufio.NewWriter(&buf2)
	if err := st2.Handle([][]byte{[]byte("GET"), []byte("a")}, bw2); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf2.Bytes(), []byte("$1\r\n1\r\n")) {
		t.Fatalf("expected key from first frame preserved, got %q", buf2.String())
	}
}

func TestSweeper(t *testing.T) {
	st := New(nil)
	st.mu.Lock()
	st.setLocked("x", "y", true, time.Now().Add(10*time.Millisecond))
	st.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	go st.StartSweeper(ctx, 20*time.Millisecond)
	time.Sleep(80 * time.Millisecond)
	cancel()

	st.mu.RLock()
	_, ok := st.data["x"]
	st.mu.RUnlock()
	if ok {
		t.Fatal("expected key expired and swept")
	}
}
