package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

var requests, failures, micros atomic.Int64

type recorder struct {
	http.ResponseWriter
	code int
}

func (r *recorder) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}

// measure counts requests, errors and time spent
func measure(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &recorder{w, 200}
		next(rec, r)
		requests.Add(1)
		micros.Add(time.Since(start).Microseconds())
		if rec.code >= 500 {
			failures.Add(1)
		}
	}
}

// metrics exposes the counters in Prometheus format
func metrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# TYPE quelpoke_requests_total counter\nquelpoke_requests_total %d\n", requests.Load())
	fmt.Fprintf(w, "# TYPE quelpoke_errors_total counter\nquelpoke_errors_total %d\n", failures.Load())
	fmt.Fprintf(w, "# TYPE quelpoke_seconds_total counter\nquelpoke_seconds_total %f\n", float64(micros.Load())/1e6)
}
