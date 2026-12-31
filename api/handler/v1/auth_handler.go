package v1

import (
	"net/http"
	"time"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/handler"
	"github.com/kikudesuyo/room-finder/api/service"
)

// HandleLogin は POST /api/auth/login
func HandleLogin(r *http.Request, requestData map[string]interface{}) (handler.Renderer, error) {
	var req entity.PostLoginRequest
	if err := handler.ValidatePublicRequest(requestData, &req); err != nil {
		return nil, err
	}
	token, err := service.Login(req.Password, time.Now())
	if err != nil {
		return nil, err
	}
	return entity.NewObjectResponse(entity.AuthResponse{Authenticated: true}).
		WithCookie(sessionCookie(r, token)), nil
}

// HandleLogout は POST /api/auth/logout (Cookie を消す)
func HandleLogout(r *http.Request, _ map[string]interface{}) (handler.Renderer, error) {
	return entity.NewNullResponse().WithCookie(clearedSessionCookie(r)), nil
}

// HandleMe は GET /api/auth/me (認証は middleware)
func HandleMe(_ *http.Request, _ map[string]interface{}) (handler.Renderer, error) {
	return entity.NewObjectResponse(entity.AuthResponse{Authenticated: true}), nil
}
