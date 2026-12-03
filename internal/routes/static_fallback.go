package routes

import (
	"bytes"
	"io/fs"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"time"

	"project/public"
)

// staticBufferLimit bounds how much of a dynamic response is buffered while
// deciding whether the static fallback applies. Responses larger than this
// commit straight to the client; 404 pages are far smaller than this limit.
const staticBufferLimit = 32 * 1024

// WithStaticFallback wraps the dynamic router so that any GET/HEAD request
// the dynamic router answers with 404 is served from the embedded public
// filesystem when a matching file exists.
//
// Business Logic:
//  1. Non-GET/HEAD requests always go straight to the dynamic router; the
//     fallback never interferes with API or form posts.
//  2. The dynamic router runs first, buffered. Dynamic routes are never
//     shadowed: any non-404 dynamic response is replayed verbatim.
//  3. If the dynamic answer is 404, the embedded filesystem is consulted.
//     Extensionless paths resolve to the directory's index.html; missing
//     paths fall back to the original dynamic 404 response.
//  4. Streaming responses (SSE, flushes) and large responses commit to the
//     client immediately, so the wrapper does not break or buffer them.
//
// Parameters:
//   - next: the dynamic application router
//
// Returns:
//   - http.Handler: dynamic router with static fallback behavior
func WithStaticFallback(next http.Handler) http.Handler {
	if next == nil {
		next = http.NotFoundHandler()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}

		buf := newBufferedResponseWriter(w, staticBufferLimit)
		next.ServeHTTP(buf, r)

		if buf.Status() == http.StatusNotFound && !buf.Committed() {
			if serveStaticFile(w, r, buf.Header()) {
				return
			}
		}

		buf.Replay()
	})
}

// copyDynamicHeaders copies the headers the dynamic middleware chain produced
// onto the static response. Security headers (CSP, X-Frame-Options,
// X-Content-Type-Options, Referrer-Policy, Permissions-Policy, HSTS) are set
// by global middleware regardless of route, so the 404 the static fallback
// replaces already carries them; discarding them would silently weaken the
// security posture of every static page. Content-Type and Content-Length are
// excluded because static serving determines those from the file itself.
func copyDynamicHeaders(dst, src http.Header) {
	for key, values := range src {
		if http.CanonicalHeaderKey(key) == "Content-Type" || http.CanonicalHeaderKey(key) == "Content-Length" {
			continue
		}
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}

// serveStaticFile writes the embedded public file matching the request path.
// dynamicHeaders carries the headers the dynamic middleware chain produced
// for the discarded 404 so application security headers survive the fallback.
// It returns false when no file matches, the path is unsafe, or the method
// is not GET/HEAD.
func serveStaticFile(w http.ResponseWriter, r *http.Request, dynamicHeaders http.Header) bool {
	publicFS := public.PublicFS()

	publicPath := strings.TrimPrefix(r.URL.Path, "/")
	publicPath = path.Clean(publicPath)
	publicPath = strings.TrimPrefix(publicPath, "/")
	if publicPath == "." {
		publicPath = ""
	}
	if publicPath == "" {
		publicPath = "index.html"
	}

	if exists, isDir := staticFileExists(publicFS, publicPath); !exists {
		return false
	} else if isDir {
		// Extensionless directory: resolve to its index.html without redirecting.
		indexPath := path.Join(publicPath, "index.html")
		if exists2, isDir2 := staticFileExists(publicFS, indexPath); !exists2 || isDir2 {
			return false
		}
		publicPath = indexPath
	}

	data, modTime, ok := readStaticBytes(publicFS, publicPath)
	if !ok {
		return false
	}

	if dynamicHeaders != nil {
		copyDynamicHeaders(w.Header(), dynamicHeaders)
	}

	if w.Header().Get("Content-Type") == "" {
		if contentType := staticContentType(publicPath); contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
	}

	http.ServeContent(w, r, publicPath, modTime, bytes.NewReader(data))
	return true
}

// staticContentType maps a file extension to its content type. It returns an
// empty string for unknown types so http.ServeContent can sniff the content.
func staticContentType(publicPath string) string {
	switch strings.ToLower(filepath.Ext(publicPath)) {
	case ".css":
		return "text/css; charset=utf-8"
	case ".gif":
		return "image/gif"
	case ".html":
		return "text/html; charset=utf-8"
	case ".ico":
		return "image/x-icon"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".js":
		return "application/javascript; charset=utf-8"
	case ".json":
		return "application/json"
	case ".png":
		return "image/png"
	case ".svg":
		return "image/svg+xml"
	case ".ttf":
		return "font/ttf"
	case ".webp":
		return "image/webp"
	case ".woff":
		return "font/woff"
	case ".woff2":
		return "font/woff2"
	}
	return ""
}

// readStaticBytes reads a file from the embedded filesystem. Paths containing
// traversal segments are rejected outright; embed.FS can never escape the
// embedded root, so this is defense in depth.
func readStaticBytes(fsys fs.FS, name string) (data []byte, modTime time.Time, ok bool) {
	if strings.Contains(name, "..") {
		return nil, time.Time{}, false
	}

	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, time.Time{}, false
	}

	// embed.FS does not preserve modtime. Use zero time.
	return b, time.Time{}, true
}

// staticFileExists reports whether name exists in the embedded filesystem.
func staticFileExists(fsys fs.FS, name string) (exists bool, isDir bool) {
	if strings.Contains(name, "..") {
		return false, false
	}

	fi, err := fs.Stat(fsys, name)
	if err != nil {
		return false, false
	}

	return true, fi.IsDir()
}

// bufferedResponseWriter buffers a dynamic response until it is either
// replayed to the client, committed by size or flush, or discarded in favor
// of the static fallback. This keeps streaming endpoints working while still
// allowing small 404 responses to be replaced.
type bufferedResponseWriter struct {
	target    http.ResponseWriter
	header    http.Header
	status    int
	buf       bytes.Buffer
	limit     int
	committed bool
}

func newBufferedResponseWriter(target http.ResponseWriter, limit int) *bufferedResponseWriter {
	return &bufferedResponseWriter{
		target: target,
		header: http.Header{},
		limit:  limit,
	}
}

func (b *bufferedResponseWriter) Header() http.Header {
	if b.committed {
		return b.target.Header()
	}
	return b.header
}

func (b *bufferedResponseWriter) WriteHeader(code int) {
	if b.committed {
		return
	}
	if b.status == 0 {
		b.status = code
	}
}

func (b *bufferedResponseWriter) Write(p []byte) (int, error) {
	if b.committed {
		return b.target.Write(p)
	}

	if b.buf.Len()+len(p) > b.limit {
		b.commit()
		return b.target.Write(p)
	}

	if b.status == 0 {
		b.status = http.StatusOK
	}

	return b.buf.Write(p)
}

// Flush implements http.Flusher. Flushing forces an early commit so that
// streaming endpoints (e.g. SSE) continue to work through the wrapper.
func (b *bufferedResponseWriter) Flush() {
	if !b.committed {
		b.commit()
	}
	if f, ok := b.target.(http.Flusher); ok {
		f.Flush()
	}
}

// Status returns the recorded status code, defaulting to 200 when the
// handler wrote a body without an explicit status.
func (b *bufferedResponseWriter) Status() int {
	if b.status == 0 {
		return http.StatusOK
	}
	return b.status
}

// Committed reports whether the response has already been sent to the client.
func (b *bufferedResponseWriter) Committed() bool {
	return b.committed
}

// Replay sends the buffered response to the client unchanged.
func (b *bufferedResponseWriter) Replay() {
	if b.committed {
		return
	}
	b.commit()
}

func (b *bufferedResponseWriter) commit() {
	if b.committed {
		return
	}
	b.committed = true

	for key, values := range b.header {
		for _, value := range values {
			b.target.Header().Add(key, value)
		}
	}

	b.target.WriteHeader(b.Status())
	if b.buf.Len() > 0 {
		_, _ = b.target.Write(b.buf.Bytes())
	}
}
