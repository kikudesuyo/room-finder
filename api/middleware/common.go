package middleware

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

const (
	// MaxBodyBytes は画面 API のリクエスト本文の上限 (16KB)
	MaxBodyBytes = 16 * 1024
	// MaxMCPBodyBytes は MCP の上限。record_offers は根拠付きの募集を 50 件まで送る
	MaxMCPBodyBytes = 1024 * 1024
)

// BodyLimit は本文を max バイトまでにする。超えた分を読むと JSON 解析が失敗する
func BodyLimit(max int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, max)
			next.ServeHTTP(w, r)
		})
	}
}

// Recovery は panic を 500 internal_error にする
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				slog.Error("panic", "method", r.Method, "path", r.URL.Path, "value", fmt.Sprint(v))
				entity.NewErrorResponse(xerror.UnknownServerErr(errors.New("panic"))).Render(w)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// RequestLog はメソッド、パス、ステータス、時間だけを出す (クエリ、ヘッダー、Cookie、本文は出さない)
func RequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", sw.status,
			"ms", time.Since(start).Milliseconds())
	})
}
