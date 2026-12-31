package v1

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/handler"
	"github.com/kikudesuyo/room-finder/api/service"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, xerror.InvalidInputErr(errors.New("invalid id"))
	}
	return id, nil
}

// HandleGetSearchList は GET /api/searches
func HandleGetSearchList(r *http.Request, _ map[string]interface{}) (handler.Renderer, error) {
	searches, err := service.ListSearches(r.Context())
	if err != nil {
		return nil, err
	}
	return entity.NewListResponse(searches), nil
}

// HandleGetOfferList は GET /api/searches/{id}/offers
func HandleGetOfferList(r *http.Request, _ map[string]interface{}) (handler.Renderer, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	offers, err := service.ListOffers(r.Context(), id)
	if err != nil {
		return nil, err
	}
	return entity.NewListResponse(offers), nil
}

// HandlePutMark は PUT /api/offers/{id}/mark
func HandlePutMark(r *http.Request, requestData map[string]interface{}) (handler.Renderer, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	var req entity.PutMarkRequest
	if err := handler.ValidatePublicRequest(requestData, &req); err != nil {
		return nil, err
	}
	offer, err := service.SetMark(r.Context(), id, req.Mark)
	if err != nil {
		return nil, err
	}
	return entity.NewObjectResponse(offer), nil
}
