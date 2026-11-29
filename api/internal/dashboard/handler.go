package dashboard

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"
)

// Loader returns the raw dashboard JSON. It is called on every request, so
// edits to the source apply without a restart. The local server reads a file;
// the Lambda entrypoint (#12) will read from S3.
type Loader func(ctx context.Context) ([]byte, error)

// FileLoader reads the fixture from path on every call.
func FileLoader(path string) Loader {
	return func(context.Context) ([]byte, error) {
		return os.ReadFile(path)
	}
}

// Handler serves GET /v1/dashboard. It does not depend on how the HTTP server
// is set up, so the Lambda entrypoint can wrap it unchanged.
type Handler struct {
	Load Loader
	Log  *slog.Logger
}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	data, err := h.Load(r.Context())
	if err != nil {
		// Don't leak file paths or bucket names to clients; log the detail.
		h.logger().Error("load fixture", "err", err)
		writeError(w, http.StatusInternalServerError, "fixture unavailable")
		return
	}
	d, err := Parse(data)
	if err != nil {
		// Validation messages describe the data only, so they are safe to return.
		h.logger().Error("invalid fixture", "err", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	body, err := json.Marshal(d)
	if err != nil {
		h.logger().Error("encode", "err", err)
		writeError(w, http.StatusInternalServerError, "encode failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

func (h Handler) logger() *slog.Logger {
	if h.Log != nil {
		return h.Log
	}
	return slog.Default()
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// LogRequests wraps h and logs one line per request: method, path, status,
// bytes and duration.
func LogRequests(h http.Handler, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(rec, r)
		log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"bytes", rec.bytes,
			"duration", time.Since(start).Round(time.Microsecond).String(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}
