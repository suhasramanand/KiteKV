package store

import (
	"bufio"
	"io"
	"testing"
)

func BenchmarkPing(b *testing.B) {
	st := New(nil)
	cmd := [][]byte{[]byte("PING")}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = st.Handle(cmd, bufio.NewWriter(io.Discard))
	}
}

func BenchmarkSet(b *testing.B) {
	st := New(nil)
	cmd := [][]byte{[]byte("SET"), []byte("k"), []byte("v")}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = st.Handle(cmd, bufio.NewWriter(io.Discard))
	}
}

func BenchmarkGetHit(b *testing.B) {
	st := New(nil)
	_ = st.Handle([][]byte{[]byte("SET"), []byte("k"), []byte("v")}, bufio.NewWriter(io.Discard))
	get := [][]byte{[]byte("GET"), []byte("k")}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = st.Handle(get, bufio.NewWriter(io.Discard))
	}
}

func BenchmarkGetMiss(b *testing.B) {
	st := New(nil)
	get := [][]byte{[]byte("GET"), []byte("missing")}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = st.Handle(get, bufio.NewWriter(io.Discard))
	}
}

func BenchmarkSetGet(b *testing.B) {
	st := New(nil)
	key := [][]byte{[]byte("SET"), []byte("k"), []byte("v")}
	get := [][]byte{[]byte("GET"), []byte("k")}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = st.Handle(key, bufio.NewWriter(io.Discard))
		_ = st.Handle(get, bufio.NewWriter(io.Discard))
	}
}
