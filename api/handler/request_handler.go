package handler

import (
	"log"
	"net/http"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

type ProcessFunc func(r *http.Request, requestData map[string]interface{}) (http.Handler, error)

func HandleRequestAndResponse(r *http.Request, w http.ResponseWriter, processFn ProcessFunc) {
	respData, err := processFn(r, map[string]interface{}{})
	if err != nil {
		if xerror.GetHTTPErrorCode(err) >= http.StatusInternalServerError {
			log.Printf("%s %s: %+v", r.Method, r.URL.Path, err)
		}
		entity.NewErrorResponse(err).ServeHTTP(w, r)
		return
	}
	respData.ServeHTTP(w, r)
}
