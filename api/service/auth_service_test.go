package service

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

func TestLogin(t *testing.T) {
	t.Cleanup(ResetLoginLimiter)
	ResetLoginLimiter()
	secret := strings.Repeat("s", 32)
	t.Setenv("JWT_SECRET", secret)
	t.Setenv("APP_PASSWORD", "correct-password")
	now := time.Now()

	token, err := Login("correct-password", now)
	if err != nil || ParseToken(token, secret, now) != nil {
		t.Fatal(err)
	}
	for range maxLoginFailures {
		if _, err := Login("wrong", now); !xerror.Is(err, xerror.CodeInvalidCredentials) {
			t.Fatal(err)
		}
	}
	// 上限のあとは正しいパスワードも断り、時間がたてば戻る
	if _, err := Login("correct-password", now); !xerror.Is(err, xerror.CodeTooManyRequests) {
		t.Fatal(err)
	}
	if _, err := Login("correct-password", now.Add(loginWindow)); err != nil {
		t.Fatal(err)
	}

	for _, short := range []string{"", "elevenchars"} {
		t.Setenv("APP_PASSWORD", short)
		if _, err := Login(short, now); !xerror.Is(err, xerror.CodeInvalidCredentials) {
			t.Fatalf("%q: %v", short, err)
		}
	}
}

func TestParseToken(t *testing.T) {
	now := time.Now()
	token, err := IssueToken("secret", now)
	if err != nil {
		t.Fatal(err)
	}
	none, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Subject: tokenSubject, ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if ParseToken(token, "secret", now) != nil {
		t.Fatal("valid token rejected")
	}
	if ParseToken(token, "other", now) == nil || ParseToken(token, "secret", now.Add(TokenTTL+time.Second)) == nil ||
		ParseToken(none, "secret", now) == nil || ParseToken(token, "", now) == nil {
		t.Fatal("invalid token accepted")
	}
}
