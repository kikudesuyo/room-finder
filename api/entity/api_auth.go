package entity

import (
	"errors"
	"strings"

	"github.com/kikudesuyo/room-finder/api/xerror"
)

// maxPasswordBytes より長い入力は照合しない
const maxPasswordBytes = 256

// PostLoginRequest は POST /api/auth/login
type PostLoginRequest struct {
	Password string `json:"password"`
}

func (r *PostLoginRequest) ValidateAndParse() error {
	if r.Password == "" || len(r.Password) > maxPasswordBytes || strings.ContainsRune(r.Password, 0) {
		return xerror.InvalidInputErr(errors.New("password length"))
	}
	return nil
}

// AuthResponse は login / me の data
type AuthResponse struct {
	Authenticated bool `json:"authenticated"`
}
