package service

import (
	"crypto/sha256"
	"crypto/subtle"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/kikudesuyo/room-finder/api/library"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

const (
	// MinPasswordRunes より短い APP_PASSWORD は設定ミスとして、誰もログインさせない
	MinPasswordRunes = 12

	// loginWindow の間に maxLoginFailures 回失敗したら、以降は照合せず断る
	maxLoginFailures = 10
	loginWindow      = 15 * time.Minute
)

// loginLimiter は失敗の時刻を持つ。利用者は 1 人で Cloud Run は最大 1 台なので、全体で 1 つをメモリに置く。
// 接続元は偽装できるので分けない
type loginLimiter struct {
	mu       sync.Mutex
	failures []time.Time
}

var limiter = &loginLimiter{}

// ResetLoginLimiter はテストで失敗の記録を消す
func ResetLoginLimiter() {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	limiter.failures = nil
}

// attempt は制限の確認、照合、失敗の記録を 1 つのロックで行う (並行した試行で上限を超えない)
func (l *loginLimiter) attempt(now time.Time, verify func() bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	recent := l.failures[:0]
	for _, t := range l.failures {
		if now.Sub(t) < loginWindow {
			recent = append(recent, t)
		}
	}
	l.failures = recent
	if len(l.failures) >= maxLoginFailures {
		return xerror.TooManyRequestsErr()
	}
	if !verify() {
		l.failures = append(l.failures, now)
		return xerror.InvalidCredentialsErr()
	}
	l.failures = nil
	return nil
}

func verifyPassword(password string) bool {
	want := library.Env("APP_PASSWORD")
	a, b := sha256.Sum256([]byte(password)), sha256.Sum256([]byte(want))
	match := subtle.ConstantTimeCompare(a[:], b[:]) == 1
	return match && utf8.RuneCountInString(want) >= MinPasswordRunes
}

// Login はパスワードを照合して、Cookie に載せるトークンを返す
func Login(password string, now time.Time) (string, error) {
	if err := limiter.attempt(now, func() bool { return verifyPassword(password) }); err != nil {
		return "", err
	}
	token, err := IssueToken(library.Env("JWT_SECRET"), now)
	if err != nil {
		return "", xerror.UnknownServerErr(err)
	}
	return token, nil
}
