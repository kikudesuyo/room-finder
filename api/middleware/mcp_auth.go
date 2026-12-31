package middleware

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/library"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

// minMCPTokenBytes より短いトークンは設定ミスとして無効にする
const minMCPTokenBytes = 32

// RequireMCPToken は固定の Bearer トークンを確認する。未設定か短すぎるときは MCP は無効 (404)
func RequireMCPToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := library.Env("MCP_TOKEN")
		if len(want) < minMCPTokenBytes {
			entity.NewErrorResponse(xerror.NotFoundErr()).Render(w)
			return
		}
		scheme, got, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		a, b := sha256.Sum256([]byte(got)), sha256.Sum256([]byte(want))
		if !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare(a[:], b[:]) != 1 {
			entity.NewErrorResponse(xerror.UnauthorizedErr(errors.New("bad mcp token"))).Render(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}
