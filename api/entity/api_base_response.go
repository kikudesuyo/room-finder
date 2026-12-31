package entity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/kikudesuyo/room-finder/api/xerror"
)

type BaseResponse struct {
	Meta     ResponseMeta   `json:"meta"`
	Err      *ResponseError `json:"error"`
	DataType string         `json:"data_type"` // object / list / null / error
	Data     interface{}    `json:"data"`
	DataList interface{}    `json:"data_list"`

	cookies []*http.Cookie
}

type ResponseMeta struct {
	StatusCode int  `json:"status_code"`
	Success    bool `json:"success"`
}

type ResponseError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewObjectResponse(data interface{}) BaseResponse { return newSuccessResponse("object", data) }
func NewListResponse(data interface{}) BaseResponse   { return newSuccessResponse("list", data) }
func NewNullResponse() BaseResponse                   { return newSuccessResponse("null", nil) }

func newSuccessResponse(typ string, data interface{}) BaseResponse {
	res := BaseResponse{
		Meta:     ResponseMeta{StatusCode: http.StatusOK, Success: true},
		DataType: typ,
	}
	if typ == "list" {
		if data == nil {
			data = []struct{}{}
		}
		res.DataList = data
	} else {
		res.Data = data
	}
	return res
}

func NewErrorResponse(err error) BaseResponse {
	return BaseResponse{
		Meta: ResponseMeta{StatusCode: xerror.GetHTTPErrorCode(err), Success: false},
		Err: &ResponseError{
			Code:    xerror.GetStringCode(err),
			Message: xerror.GetErrorMessage(err),
		},
		DataType: "error",
	}
}

// WithStatus は成功レスポンスのステータスを変える (201 など)
func (r BaseResponse) WithStatus(code int) BaseResponse {
	r.Meta.StatusCode = code
	return r
}

// WithCookie はレスポンスに Set-Cookie を足す
func (r BaseResponse) WithCookie(c *http.Cookie) BaseResponse {
	r.cookies = append(append([]*http.Cookie{}, r.cookies...), c)
	return r
}

func (r BaseResponse) Render(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	for _, c := range r.cookies {
		http.SetCookie(w, c)
	}
	w.WriteHeader(r.GetStatusCode())
	_, _ = fmt.Fprint(w, r.GetBody())
}

func (r BaseResponse) GetStatusCode() int { return r.Meta.StatusCode }

func (r BaseResponse) GetBody() string {
	buf := new(bytes.Buffer)
	e := json.NewEncoder(buf)
	e.SetEscapeHTML(false)
	_ = e.Encode(r)
	return buf.String()
}
