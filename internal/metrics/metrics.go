package metrics

import (
	"fmt"
	"io"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

// Counters holds operational metrics (Prometheus exposition in WritePrometheus).
type Counters struct {
	ConnectionsAccepted atomic.Uint64
	CommandsProcessed   atomic.Uint64
	Errors              atomic.Uint64
	ActiveHandlers      atomic.Int64
	KeysExpired         atomic.Uint64
	KeysEvicted         atomic.Uint64
	BytesRead           atomic.Uint64
	BytesWritten        atomic.Uint64

	CmdPing   atomic.Uint64
	CmdSet    atomic.Uint64
	CmdGet    atomic.Uint64
	CmdDel    atomic.Uint64
	CmdExists atomic.Uint64
	CmdExpire atomic.Uint64
	CmdTTL    atomic.Uint64
	CmdOther  atomic.Uint64

	reqHist secondsHistogram
	aofHist secondsHistogram
}

// NewCounters returns counters with initialized histograms.
func NewCounters() *Counters {
	c := &Counters{}
	c.reqHist = newSecondsHistogram()
	c.aofHist = newSecondsHistogram()
	return c
}

// IncCommand increments per-command counters (first token uppercased).
func (c *Counters) IncCommand(name string) {
	if c == nil {
		return
	}
	switch strings.ToUpper(name) {
	case "PING":
		c.CmdPing.Add(1)
	case "SET":
		c.CmdSet.Add(1)
	case "GET":
		c.CmdGet.Add(1)
	case "DEL":
		c.CmdDel.Add(1)
	case "EXISTS":
		c.CmdExists.Add(1)
	case "EXPIRE":
		c.CmdExpire.Add(1)
	case "TTL":
		c.CmdTTL.Add(1)
	default:
		c.CmdOther.Add(1)
	}
}

// AddKeysExpired records keys removed due to TTL (lazy or sweeper).
func (c *Counters) AddKeysExpired(n uint64) {
	if c == nil || n == 0 {
		return
	}
	c.KeysExpired.Add(n)
}

// AddKeysEvicted records keys removed due to max-keys eviction.
func (c *Counters) AddKeysEvicted(n uint64) {
	if c == nil || n == 0 {
		return
	}
	c.KeysEvicted.Add(n)
}

// AddBytesRead adds to the TCP bytes-read counter.
func (c *Counters) AddBytesRead(n uint64) {
	if c == nil || n == 0 {
		return
	}
	c.BytesRead.Add(n)
}

// AddBytesWritten adds to the TCP bytes-written counter.
func (c *Counters) AddBytesWritten(n uint64) {
	if c == nil || n == 0 {
		return
	}
	c.BytesWritten.Add(n)
}

// ObserveCommandLatency records end-to-end time for one successfully handled command (parse + execute + flush).
func (c *Counters) ObserveCommandLatency(d time.Duration) {
	if c == nil {
		return
	}
	c.reqHist.observe(d)
}

// ObserveAOFAppend records wall time for one AOF Append (including fsync when policy is always).
func (c *Counters) ObserveAOFAppend(d time.Duration) {
	if c == nil {
		return
	}
	c.aofHist.observe(d)
}

// WritePrometheus writes text exposition 0.0.4-style samples.
func (c *Counters) WritePrometheus(w io.Writer, keyCount int64) {
	if c == nil {
		return
	}
	fmt.Fprintf(w, "# HELP kitekv_connections_accepted_total Total TCP connections accepted.\n")
	fmt.Fprintf(w, "# TYPE kitekv_connections_accepted_total counter\n")
	fmt.Fprintf(w, "kitekv_connections_accepted_total %d\n", c.ConnectionsAccepted.Load())

	fmt.Fprintf(w, "# HELP kitekv_commands_processed_total Total commands parsed and dispatched.\n")
	fmt.Fprintf(w, "# TYPE kitekv_commands_processed_total counter\n")
	fmt.Fprintf(w, "kitekv_commands_processed_total %d\n", c.CommandsProcessed.Load())

	fmt.Fprintf(w, "# HELP kitekv_command_errors_total Protocol or handler errors.\n")
	fmt.Fprintf(w, "# TYPE kitekv_command_errors_total counter\n")
	fmt.Fprintf(w, "kitekv_command_errors_total %d\n", c.Errors.Load())

	fmt.Fprintf(w, "# HELP kitekv_keys_expired_total Keys removed due to TTL.\n")
	fmt.Fprintf(w, "# TYPE kitekv_keys_expired_total counter\n")
	fmt.Fprintf(w, "kitekv_keys_expired_total %d\n", c.KeysExpired.Load())

	fmt.Fprintf(w, "# HELP kitekv_keys_evicted_total Keys removed due to max-keys eviction.\n")
	fmt.Fprintf(w, "# TYPE kitekv_keys_evicted_total counter\n")
	fmt.Fprintf(w, "kitekv_keys_evicted_total %d\n", c.KeysEvicted.Load())

	fmt.Fprintf(w, "# HELP kitekv_tcp_bytes_read_total Bytes read from TCP clients.\n")
	fmt.Fprintf(w, "# TYPE kitekv_tcp_bytes_read_total counter\n")
	fmt.Fprintf(w, "kitekv_tcp_bytes_read_total %d\n", c.BytesRead.Load())

	fmt.Fprintf(w, "# HELP kitekv_tcp_bytes_written_total Bytes written to TCP clients.\n")
	fmt.Fprintf(w, "# TYPE kitekv_tcp_bytes_written_total counter\n")
	fmt.Fprintf(w, "kitekv_tcp_bytes_written_total %d\n", c.BytesWritten.Load())

	fmt.Fprintf(w, "# HELP kitekv_commands_total Commands by type label.\n")
	fmt.Fprintf(w, "# TYPE kitekv_commands_total counter\n")
	fmt.Fprintf(w, "kitekv_commands_total{type=\"ping\"} %d\n", c.CmdPing.Load())
	fmt.Fprintf(w, "kitekv_commands_total{type=\"set\"} %d\n", c.CmdSet.Load())
	fmt.Fprintf(w, "kitekv_commands_total{type=\"get\"} %d\n", c.CmdGet.Load())
	fmt.Fprintf(w, "kitekv_commands_total{type=\"del\"} %d\n", c.CmdDel.Load())
	fmt.Fprintf(w, "kitekv_commands_total{type=\"exists\"} %d\n", c.CmdExists.Load())
	fmt.Fprintf(w, "kitekv_commands_total{type=\"expire\"} %d\n", c.CmdExpire.Load())
	fmt.Fprintf(w, "kitekv_commands_total{type=\"ttl\"} %d\n", c.CmdTTL.Load())
	fmt.Fprintf(w, "kitekv_commands_total{type=\"other\"} %d\n", c.CmdOther.Load())

	fmt.Fprintf(w, "# HELP kitekv_active_handlers Connections in handleConn.\n")
	fmt.Fprintf(w, "# TYPE kitekv_active_handlers gauge\n")
	fmt.Fprintf(w, "kitekv_active_handlers %d\n", c.ActiveHandlers.Load())

	fmt.Fprintf(w, "# HELP kitekv_keys_current Approximate keys in store.\n")
	fmt.Fprintf(w, "# TYPE kitekv_keys_current gauge\n")
	fmt.Fprintf(w, "kitekv_keys_current %d\n", keyCount)

	fmt.Fprintf(w, "# HELP kitekv_goroutines runtime.NumGoroutine snapshot.\n")
	fmt.Fprintf(w, "# TYPE kitekv_goroutines gauge\n")
	fmt.Fprintf(w, "kitekv_goroutines %d\n", runtime.NumGoroutine())

	fmt.Fprintf(w, "# HELP kitekv_request_duration_seconds Command handling latency (parse through handler).\n")
	fmt.Fprintf(w, "# TYPE kitekv_request_duration_seconds histogram\n")
	c.reqHist.writePrometheus(w, "kitekv_request_duration_seconds")

	fmt.Fprintf(w, "# HELP kitekv_aof_append_duration_seconds AOF Append wall time (includes fsync when always).\n")
	fmt.Fprintf(w, "# TYPE kitekv_aof_append_duration_seconds histogram\n")
	c.aofHist.writePrometheus(w, "kitekv_aof_append_duration_seconds")
}
