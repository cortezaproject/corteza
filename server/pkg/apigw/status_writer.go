package apigw

import (
	"bufio"
	"net"
	"net/http"
	"sync/atomic"
)

// statusWriter is a ResponseWriter that remembers the status a route answered
// with: the first final WriteHeader, or 200 once a body is written without one
type statusWriter struct {
	http.ResponseWriter
	code atomic.Int32
}

func newStatusWriter(w http.ResponseWriter) *statusWriter {
	return &statusWriter{ResponseWriter: w}
}

func (w *statusWriter) WriteHeader(code int) {
	if code >= http.StatusOK {
		w.code.CompareAndSwap(0, int32(code))
	}

	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	w.code.CompareAndSwap(0, http.StatusOK)
	return w.ResponseWriter.Write(b)
}

// Status is the status sent, 200 when nothing was written
func (w *statusWriter) Status() int {
	if c := w.code.Load(); c != 0 {
		return int(c)
	}

	return http.StatusOK
}

func (w *statusWriter) Flush() {
	w.code.CompareAndSwap(0, http.StatusOK)
	http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return http.NewResponseController(w.ResponseWriter).Hijack()
}

func (w *statusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
