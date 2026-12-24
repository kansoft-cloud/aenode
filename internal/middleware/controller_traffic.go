package middleware

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
)

// ControllerTrafficRecorder records L3 HTTP traffic for a controller.
type ControllerTrafficRecorder interface {
	RecordHTTPTraffic(ctrlID, remoteAddr string, reqBytes, respBytes uint64, steadyState bool)
}

type countingReadCloser struct {
	rc    io.ReadCloser
	bytes *uint64
}

func (c *countingReadCloser) Read(p []byte) (int, error) {
	n, err := c.rc.Read(p)
	if n > 0 {
		*c.bytes += uint64(n)
	}
	return n, err
}

func (c *countingReadCloser) Close() error {
	return c.rc.Close()
}

type countingResponseWriter struct {
	http.ResponseWriter
	statusCode  int
	bytes       uint64
	wroteHeader bool
}

func (w *countingResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.statusCode = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *countingResponseWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(p)
	if n > 0 {
		w.bytes += uint64(n)
	}
	return n, err
}

func (w *countingResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hj, ok := w.ResponseWriter.(http.Hijacker); ok {
		return hj.Hijack()
	}
	return nil, nil, errors.New("hijacker not supported")
}

func (w *countingResponseWriter) Flush() {
	if fl, ok := w.ResponseWriter.(http.Flusher); ok {
		fl.Flush()
	}
}

// ControllerTrafficMeter measures L3 HTTP bytes for requests authenticated with a controller API key.
// Browser JWT users are excluded so Web UI actions do not skew controller SIM usage.
func ControllerTrafficMeter(store ControllerTrafficRecorder, steadyState bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if store == nil {
				next.ServeHTTP(w, r)
				return
			}
			ak := GetAPIKeyFromContext(r.Context())
			if ak == nil || ak.ControllerID() == "" {
				next.ServeHTTP(w, r)
				return
			}
			ctrlID := ak.ControllerID()

			var reqBodyBytes uint64
			if r.Body != nil {
				r.Body = &countingReadCloser{rc: r.Body, bytes: &reqBodyBytes}
			}

			cw := &countingResponseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			next.ServeHTTP(cw, r)

			reqBytes := estimateHTTPRequestHeaderBytes(r) + reqBodyBytes
			respBytes := estimateHTTPResponseHeaderBytes(cw.Header(), cw.statusCode) + cw.bytes

			store.RecordHTTPTraffic(ctrlID, r.RemoteAddr, reqBytes, respBytes, steadyState)
		})
	}
}

func estimateHTTPRequestHeaderBytes(r *http.Request) uint64 {
	// Request line: METHOD SP URI SP PROTO CRLF
	total := uint64(len(r.Method) + 1 + len(r.RequestURI) + 1 + len(r.Proto) + 2)
	if r.Host != "" {
		total += uint64(len("Host: ") + len(r.Host) + 2)
	}
	for k, vals := range r.Header {
		for _, v := range vals {
			total += uint64(len(k) + 2 + len(v) + 2)
		}
	}
	total += 2 // final CRLF
	return total
}

func estimateHTTPResponseHeaderBytes(h http.Header, statusCode int) uint64 {
	// Status line: HTTP/1.1 200 OK\r\n (~17 bytes)
	total := uint64(len("HTTP/1.1 ") + len(strconv.Itoa(statusCode)) + 5 + 2)
	for k, vals := range h {
		for _, v := range vals {
			total += uint64(len(k) + 2 + len(v) + 2)
		}
	}
	total += 2 // final CRLF
	return total
}
