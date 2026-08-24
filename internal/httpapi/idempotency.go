package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"

	"hwj-gowork-109/internal/domain"
	"hwj-gowork-109/internal/httpx"
	"hwj-gowork-109/internal/sqlite"
)

// decodeBody 解析 JSON 请求体；空体视为空对象。
func decodeBody(r *http.Request, v any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return httpx.Validation("读取请求体失败")
	}
	if len(body) == 0 {
		return nil
	}
	if err := json.Unmarshal(body, v); err != nil {
		return httpx.Validation("请求体不是合法 JSON: " + err.Error())
	}
	return nil
}

// rawBody 读取原始请求体（幂等包装用）。
func rawBody(r *http.Request) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r.Body, 4<<20))
}

// captureWriter 捕获响应以便幂等回放。
type captureWriter struct {
	header http.Header
	status int
	buf    []byte
}

func newCaptureWriter() *captureWriter {
	return &captureWriter{header: http.Header{}, status: http.StatusOK}
}

func (c *captureWriter) Header() http.Header { return c.header }

func (c *captureWriter) WriteHeader(status int) { c.status = status }

func (c *captureWriter) Write(b []byte) (int, error) {
	c.buf = append(c.buf, b...)
	return len(b), nil
}

// idempotent 幂等包装：携带 Idempotency-Key 的 POST 请求，
// 相同键与相同负载直接回放首次响应；相同键不同负载返回 409。
func (s *Server) idempotent(next httpx.Handler) httpx.Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			return next(w, r)
		}
		body, err := rawBody(r)
		if err != nil {
			return httpx.Validation("读取请求体失败")
		}
		sum := sha256.Sum256(body)
		hash := hex.EncodeToString(sum[:])
		rec, err := s.db.Repos().GetIdempotency(r.Context(), key)
		if err == nil {
			if rec.RequestHash != hash || rec.Method != r.Method || rec.Path != r.URL.Path {
				return httpx.IdempotencyConflict("幂等键已被不同负载使用")
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("X-Idempotent-Replay", "true")
			w.WriteHeader(rec.StatusCode)
			_, _ = w.Write([]byte(rec.ResponseJSON))
			return nil
		}
		if err != sqlite.ErrNotFound {
			return httpx.Internal(err)
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		cw := newCaptureWriter()
		if err := next(cw, r); err != nil {
			return err
		}
		if cw.status >= 200 && cw.status < 300 {
			_ = s.db.Repos().PutIdempotency(r.Context(), &domain.IdempotencyRecord{
				Key: key, Method: r.Method, Path: r.URL.Path,
				RequestHash: hash, StatusCode: cw.status, ResponseJSON: string(cw.buf),
				CreatedAt: s.svc.Clock().Now().UnixMilli(),
			})
		}
		for k, vs := range cw.header {
			for _, v := range vs {
				w.Header().Set(k, v)
			}
		}
		w.WriteHeader(cw.status)
		_, _ = w.Write(cw.buf)
		return nil
	}
}
