package middleware

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"taller-frenos-api/domain"
)

type responseBuffer struct {
	header     http.Header
	body       bytes.Buffer
	statusCode int
}

func newResponseBuffer() *responseBuffer {
	return &responseBuffer{
		header:     make(http.Header),
		statusCode: http.StatusOK,
	}
}

func (rb *responseBuffer) Header() http.Header {
	return rb.header
}

func (rb *responseBuffer) WriteHeader(code int) {
	rb.statusCode = code
}

func (rb *responseBuffer) Write(b []byte) (int, error) {
	return rb.body.Write(b)
}

func Idempotency(repo domain.IdempotencyRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				next.ServeHTTP(w, r)
				return
			}

			key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
			if key == "" {
				next.ServeHTTP(w, r)
				return
			}

			endpoint := r.Method + " " + r.URL.Path

			record, err := repo.Get(r.Context(), key)
			if err == nil {
				if record.Endpoint != endpoint {
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					w.WriteHeader(http.StatusConflict)
					_, _ = w.Write([]byte(`{"error":"la Idempotency-Key ya fue utilizada en otro endpoint"}`))
					return
				}

				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("X-Idempotent-Replay", "true")
				w.WriteHeader(record.StatusCode)
				_, _ = w.Write(record.ResponseBody)
				return
			}

			if !errors.Is(err, domain.ErrNotFound) {
				slog.ErrorContext(r.Context(), "error consultando idempotency key", "key", key, "error", err)
				next.ServeHTTP(w, r)
				return
			}

			buf := newResponseBuffer()
			next.ServeHTTP(buf, r)

			for k, vals := range buf.header {
				for _, v := range vals {
					w.Header().Add(k, v)
				}
			}
			w.WriteHeader(buf.statusCode)
			_, _ = w.Write(buf.body.Bytes())

			if buf.statusCode >= 200 && buf.statusCode < 300 {
				if saveErr := repo.Save(r.Context(), domain.IdempotencyRecord{
					Key:          key,
					Endpoint:     endpoint,
					StatusCode:   buf.statusCode,
					ResponseBody: buf.body.Bytes(),
				}); saveErr != nil {
					slog.ErrorContext(r.Context(), "error guardando idempotency key", "key", key, "error", saveErr)
				}
			}
		})
	}
}
