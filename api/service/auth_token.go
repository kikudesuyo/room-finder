package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// TokenTTL はセッション (Cookie と JWT) の有効期間
	TokenTTL = 30 * 24 * time.Hour
	// CookieName はセッション Cookie の名前
	CookieName = "room_finder_session"
)

var ErrInvalidToken = errors.New("invalid token")

// tokenSubject は利用者が 1 人なので固定
const tokenSubject = "owner"

// IssueToken は HS256 の JWT (有効 30 日) を発行する
func IssueToken(secret string, now time.Time) (string, error) {
	if secret == "" {
		return "", errors.New("jwt secret is empty")
	}
	claims := jwt.RegisteredClaims{
		Subject:   tokenSubject,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseToken は署名、期限、アルゴリズム (HS256 のみ) を検証する
func ParseToken(token, secret string, now time.Time) error {
	if secret == "" || token == "" {
		return ErrInvalidToken
	}
	var claims jwt.RegisteredClaims
	parsed, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (interface{}, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(func() time.Time { return now }),
	)
	if err != nil || !parsed.Valid || claims.Subject != tokenSubject {
		return ErrInvalidToken
	}
	return nil
}
