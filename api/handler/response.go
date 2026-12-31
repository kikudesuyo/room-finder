package handler

import "net/http"

// Renderer は HTTP レスポンスの描画を抽象化する
type Renderer interface {
	Render(w http.ResponseWriter)
	GetStatusCode() int
	GetBody() string
}
