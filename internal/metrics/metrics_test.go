package metrics

import (
	"bytes"
	"testing"
	"time"
)

func TestWritePrometheus_IncludesHistograms(t *testing.T) {
	c := NewCounters()
	c.ConnectionsAccepted.Add(1)
	c.ObserveCommandLatency(50 * time.Microsecond)
	c.ObserveAOFAppend(time.Millisecond)
	var buf bytes.Buffer
	c.WritePrometheus(&buf, 2)
	s := buf.String()
	if !bytes.Contains([]byte(s), []byte("kitekv_request_duration_seconds_bucket")) {
		t.Fatalf("missing request histogram: %s", s)
	}
	if !bytes.Contains([]byte(s), []byte("kitekv_aof_append_duration_seconds_count")) {
		t.Fatalf("missing aof histogram: %s", s)
	}
	if !bytes.Contains([]byte(s), []byte("kitekv_tcp_bytes_read_total")) {
		t.Fatalf("missing bytes counter: %s", s)
	}
}
