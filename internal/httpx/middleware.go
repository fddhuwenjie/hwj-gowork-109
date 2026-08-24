package httpx

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"hwj-gowork-109/internal/logx"
)

// Middleware 中间件。
type Middleware func(Handler) Handler

func applyMiddleware(h Handler, mws []Middleware) Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// statusRecorder 记录响应状态码。
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func newRequestID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Recover panic 恢复中间件。
func Recover(logger *logx.Logger) Middleware {
	return func(next Handler) Handler {
		return func(w http.ResponseWriter, r *http.Request) (err error) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("http panic", map[string]any{
						"panic":      rec,
						"path":       r.URL.Path,
						"request_id": RequestID(r.Context()),
					})
					err = Internal(nil2error(rec))
				}
			}()
			return next(w, r)
		}
	}
}

func nil2error(v any) error {
	if e, ok := v.(error); ok {
		return e
	}
	return &APIError{HTTPStatus: http.StatusInternalServerError, Code: "internal", Message: "内部错误"}
}

// AccessLog 访问日志中间件。
func AccessLog(logger *logx.Logger) Middleware {
	return func(next Handler) Handler {
		return func(w http.ResponseWriter, r *http.Request) error {
			start := time.Now()
			id := r.Header.Get("X-Request-ID")
			if id == "" {
				id = newRequestID()
			}
			r = r.WithContext(withRequestID(r.Context(), id))
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			err := next(rec, r)
			fields := map[string]any{
				"method":     r.Method,
				"path":       r.URL.Path,
				"status":     rec.status,
				"cost_ms":    time.Since(start).Milliseconds(),
				"request_id": id,
			}
			if err != nil {
				fields["error"] = err.Error()
			}
			logger.Info("http access", fields)
			return err
		}
	}
}
