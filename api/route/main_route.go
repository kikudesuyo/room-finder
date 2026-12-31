package route

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/handler"
	v1 "github.com/kikudesuyo/room-finder/api/handler/v1"
	"github.com/kikudesuyo/room-finder/api/mcpserver"
	"github.com/kikudesuyo/room-finder/api/middleware"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

func handleFunc(fn handler.ProcessFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handler.HandleRequestAndResponse(w, r, fn)
	}
}

// NewRouter は /api 配下のルーターを返す
func NewRouter() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recovery, middleware.RequestLog)

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		entity.NewErrorResponse(xerror.NotFoundErr()).Render(w)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		entity.NewErrorResponse(xerror.MethodNotAllowedErr()).Render(w)
	})

	r.Route("/api", func(r chi.Router) {
		r.With(middleware.RequireMCPToken, middleware.BodyLimit(middleware.MaxMCPBodyBytes)).
			Handle("/mcp", mcpserver.NewHandler())

		r.Group(func(r chi.Router) {
			r.Use(middleware.BodyLimit(middleware.MaxBodyBytes))
			r.Get("/health", handleFunc(v1.HandleHealth))
			r.Post("/auth/login", handleFunc(v1.HandleLogin))
			r.Post("/auth/logout", handleFunc(v1.HandleLogout))

			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAuth)
				r.Get("/auth/me", handleFunc(v1.HandleMe))
				r.Get("/searches", handleFunc(v1.HandleGetSearchList))
				r.Get("/searches/{id}/offers", handleFunc(v1.HandleGetOfferList))
				r.Post("/searches", handleFunc(v1.HandlePostSearch))
				r.Post("/searches/{id}/replace", handleFunc(v1.HandlePostReplaceSearch))
				r.Put("/offers/{id}/mark", handleFunc(v1.HandlePutMark))
			})
		})
	})
	return r
}
