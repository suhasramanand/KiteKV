package persistence

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"testing"

	"kitek/internal/config"
	"kitek/internal/protocol"
)

func TestReadNext_RoundTrip(t *testing.T) {
	var buf bytes.Buffer
	payload := protocol.EncodeArrayOfBulkStrings([][]byte{[]byte("SET"), []byte("a"), []byte("b")})
	if _, err := buf.WriteString(magic); err != nil {
		t.Fatal(err)
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(payload)))
	buf.Write(hdr[:])
	buf.Write(payload)

	got, err := ReadNext(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("payload mismatch")
	}
	_, err = ReadNext(&buf)
	if err != io.EOF {
		t.Fatalf("want EOF got %v", err)
	}
}

func TestAOFAppendIntegration(t *testing.T) {
	t.Parallel()
	path := t.TempDir() + "/test.aof"
	a, err := Open(path, config.AppendFsyncAlways)
	if err != nil {
		t.Fatal(err)
	}
	p := protocol.EncodeArrayOfBulkStrings([][]byte{[]byte("SET"), []byte("x"), []byte("y")})
	if err := a.Append(p); err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}

	f, err := OpenRead(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out, err := ReadNext(f)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(p) {
		t.Fatalf("read back mismatch")
	}
}

func TestReadNextFromFile_PartialTailEOF(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "x.aof")
	payload := protocol.EncodeArrayOfBulkStrings([][]byte{[]byte("SET"), []byte("a"), []byte("b")})
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(magic); err != nil {
		t.Fatal(err)
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(payload)))
	if _, err := f.Write(hdr[:]); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(payload); err != nil {
		t.Fatal(err)
	}
	// Incomplete next record: magic + 1 byte of length field.
	if _, err := f.WriteString(magic); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte{0}); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	f, err = os.OpenFile(path, os.O_RDWR, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	off := int64(0)
	p1, next, err := ReadNextFromFile(f, off)
	if err != nil {
		t.Fatal(err)
	}
	if string(p1) != string(payload) {
		t.Fatalf("first payload mismatch")
	}
	_, _, err = ReadNextFromFile(f, next)
	if err != io.EOF {
		t.Fatalf("want EOF on partial tail got %v", err)
	}
}
