package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

type ProcessFunc func(r *http.Request, requestData map[string]interface{}) (Renderer, error)

// HandleRequestAndResponse は全エンドポイント共通の入口。パラメータ解析、処理、エラーのレスポンス化をする
func HandleRequestAndResponse(w http.ResponseWriter, r *http.Request, processFn ProcessFunc) {
	data, err := getParameters(r)
	if err != nil {
		renderError(w, r, err)
		return
	}
	resp, err := processFn(r, data)
	if err != nil {
		renderError(w, r, err)
		return
	}
	resp.Render(w)
}

func renderError(w http.ResponseWriter, r *http.Request, err error) {
	resp := entity.NewErrorResponse(err)
	if resp.GetStatusCode() >= http.StatusInternalServerError {
		// 原因だけを出す (リクエスト本文、Cookie、URL は出さない)
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path,
			"code", resp.Err.Code, "cause", xerror.Cause(err))
	}
	resp.Render(w)
}

// getParameters は JSON 本文 (POST / PATCH) を map にする。本文の上限は route の BodyLimit
func getParameters(r *http.Request) (map[string]interface{}, error) {
	data := make(map[string]interface{})
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
	default:
		return data, nil
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return data, nil
	}
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, xerror.InvalidInputErr(errors.New("invalid json body"))
	}
	if data == nil { // 本文が null
		data = make(map[string]interface{})
	}
	return data, nil
}

// ValidatePublicRequest はパラメータを構造体へ入れて検証する。型が合わないものは invalid_input
func ValidatePublicRequest(requestData map[string]interface{}, req entity.Request) error {
	b, err := json.Marshal(requestData)
	if err != nil {
		return xerror.InvalidInputErr(err)
	}
	if err := json.Unmarshal(b, req); err != nil {
		return xerror.InvalidInputErr(errors.New("invalid field type"))
	}
	return req.ValidateAndParse()
}
