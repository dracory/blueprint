package middlewares

import (
	"bufio"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/dracory/rtr"
)

// RedactingLoggerMiddleware is a drop-in replacement for rtr's request
// logger. It preserves the same operational log shape but redacts
// credential-like query values before writing RequestURI to stdout. This
// matters for auth callback parameters such as once and for accidental
// token/api-key query parameters.
func RedactingLoggerMiddleware() rtr.MiddlewareInterface {
	return rtr.NewMiddleware().
		SetName("Redacting Logger").
		SetHandler(redactingLoggerHandler)
}

func redactingLoggerHandler(next http.Handler) http.Handler {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := newRedactingWrapResponseWriter(w)
		started := time.Now()

		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		logger.Printf("\"%s %s://%s%s %s\" from %s - ",
			r.Method, scheme, r.Host, redactedRequestURI(r), r.Proto, r.RemoteAddr)

		next.ServeHTTP(ww, r)

		logger.Printf("%03d %dB in %s", ww.status, ww.bytesWritten, time.Since(started))
	})
}

func redactedRequestURI(r *http.Request) string {
	requestURI := r.RequestURI
	if requestURI == "" {
		requestURI = r.URL.RequestURI()
	}
	queryIndex := strings.IndexByte(requestURI, '?')
	if queryIndex < 0 {
		return requestURI
	}
	return requestURI[:queryIndex] + "?" + redactSensitiveQuery(r.URL.RawQuery)
}

type redactingWrapResponseWriter struct {
	http.ResponseWriter
	status       int
	bytesWritten int
	wroteHeader  bool
}

func newRedactingWrapResponseWriter(w http.ResponseWriter) *redactingWrapResponseWriter {
	return &redactingWrapResponseWriter{ResponseWriter: w, status: http.StatusOK}
}

func (w *redactingWrapResponseWriter) WriteHeader(code int) {
	if w.wroteHeader {
		w.ResponseWriter.WriteHeader(code)
		return
	}
	w.wroteHeader = true
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *redactingWrapResponseWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(p)
	w.bytesWritten += n
	return n, err
}

func (w *redactingWrapResponseWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *redactingWrapResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrNotSupported
	}
	return hijacker.Hijack()
}

func (w *redactingWrapResponseWriter) Push(target string, opts *http.PushOptions) error {
	pusher, ok := w.ResponseWriter.(http.Pusher)
	if !ok {
		return http.ErrNotSupported
	}
	return pusher.Push(target, opts)
}
