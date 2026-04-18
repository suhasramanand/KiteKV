package metrics

import (
	"fmt"
	"io"
	"math"
	"sync/atomic"
	"time"
)

// secondsHistogram is a Prometheus-style cumulative histogram (each +bucket counts ops with duration <= le).
type secondsHistogram struct {
	upper []float64
	count []atomic.Uint64
	sumNs atomic.Uint64
	n     atomic.Uint64
}

func newSecondsHistogram() secondsHistogram {
	upper := []float64{
		50e-6, 100e-6, 250e-6, 500e-6,
		1e-3, 2.5e-3, 5e-3, 10e-3, 25e-3, 50e-3,
		0.1, 0.25, 0.5, 1, 2,
		math.Inf(1),
	}
	return secondsHistogram{
		upper: upper,
		count: make([]atomic.Uint64, len(upper)),
	}
}

func (h *secondsHistogram) observe(d time.Duration) {
	sec := float64(d.Nanoseconds()) / 1e9
	ns := uint64(d.Nanoseconds())
	h.sumNs.Add(ns)
	h.n.Add(1)
	for i, le := range h.upper {
		if sec <= le || math.IsInf(le, 1) {
			h.count[i].Add(1)
		}
	}
}

func formatLe(le float64) string {
	if math.IsInf(le, 1) {
		return "+Inf"
	}
	return fmt.Sprintf("%g", le)
}

func (h *secondsHistogram) writePrometheus(w io.Writer, name string) {
	for i, le := range h.upper {
		fmt.Fprintf(w, "%s_bucket{le=%q} %d\n", name, formatLe(le), h.count[i].Load())
	}
	fmt.Fprintf(w, "%s_sum %g\n", name, float64(h.sumNs.Load())/1e9)
	fmt.Fprintf(w, "%s_count %d\n", name, h.n.Load())
}
