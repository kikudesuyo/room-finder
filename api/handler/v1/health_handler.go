package v1

import (
	"net/http"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/handler"
)

// HandleHealth は GET /api/health
func HandleHealth(r *http.Request, _ map[string]interface{}) (handler.Renderer, error) {
	return entity.NewNullResponse(), nil
}
