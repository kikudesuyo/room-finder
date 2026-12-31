package middleware

import (
	"errors"
	"net/http"
	"time"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/library"
	"github.com/kikudesuyo/room-finder/api/service"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

// RequireAuth はセッション Cookie の JWT を検証する。失敗は 401 unauthorized
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(service.CookieName)
		if err != nil {
			entity.NewErrorResponse(xerror.UnauthorizedErr(errors.New("no session cookie"))).Render(w)
			return
		}
		if err := service.ParseToken(c.Value, library.Env("JWT_SECRET"), time.Now()); err != nil {
			entity.NewErrorResponse(xerror.UnauthorizedErr(err)).Render(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}
