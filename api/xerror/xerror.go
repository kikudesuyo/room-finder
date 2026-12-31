// Package xerror はエラーコードと HTTP ステータスの対応を持つ。
// error.code は画面が分岐するための文字列。
package xerror

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/morikuni/failure"
)

// クライアントに返すコード
const (
	CodeInvalidInput       failure.StringCode = "invalid_input"
	CodeInvalidCredentials failure.StringCode = "invalid_credentials"
	CodeUnauthorized       failure.StringCode = "unauthorized"
	CodeTooManyRequests    failure.StringCode = "too_many_requests"
	CodeNotFound           failure.StringCode = "not_found"
	CodeMethodNotAllowed   failure.StringCode = "method_not_allowed"
	CodeInternal           failure.StringCode = "internal_error"
)

// リポジトリ層からサービス層へ返す内部コード (HTTP では 500 の internal_error として出る)
const (
	CodeDBDuplicateEntry failure.StringCode = "db_duplicate_entry"
	CodeDBRecordNotFound failure.StringCode = "db_record_not_found"
)

var statusByCode = map[failure.StringCode]int{
	CodeInvalidInput:       http.StatusBadRequest,
	CodeInvalidCredentials: http.StatusUnauthorized,
	CodeUnauthorized:       http.StatusUnauthorized,
	CodeTooManyRequests:    http.StatusTooManyRequests,
	CodeNotFound:           http.StatusNotFound,
	CodeMethodNotAllowed:   http.StatusMethodNotAllowed,
	CodeInternal:           http.StatusInternalServerError,
}

// publicCode はクライアントに出してよいコードを返す。内部コードと未知のエラーは internal_error
func publicCode(err error) failure.StringCode {
	code, ok := failure.CodeOf(err)
	if !ok {
		return CodeInternal
	}
	sc, ok := code.(failure.StringCode)
	if !ok {
		return CodeInternal
	}
	if _, known := statusByCode[sc]; !known {
		return CodeInternal
	}
	return sc
}

func GetHTTPErrorCode(err error) int {
	return statusByCode[publicCode(err)]
}

func GetStringCode(err error) string {
	return string(publicCode(err))
}

// GetErrorMessage はクライアントに返す短い名詞句。原因 (cause) は含めない
func GetErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	if publicCode(err) == CodeInternal {
		return messageInternal
	}
	if msg, ok := failure.MessageOf(err); ok {
		return msg
	}
	return messageInternal
}

// Is は err がコード code を持つかを返す
func Is(err error, code failure.StringCode) bool {
	return failure.Is(err, code)
}

// Cause はログ用の原因文字列を返す
func Cause(err error) string {
	if err == nil {
		return ""
	}
	cause := err
	if c := failure.CauseOf(err); c != nil {
		cause = c
	}
	// DB ドライバのエラーは本文に host や user を含みうるので、種類だけにする
	if isDriverError(cause) {
		return DBErrorSummary(cause)
	}
	return cause.Error()
}

// DBErrorSummary は DB エラーをログに出せる文字列にする。
// PgError なら Code だけ、それ以外は一番内側のエラーの型名だけ (本文は出さない)
func DBErrorSummary(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return "database error: pg code " + pgErr.Code
	}
	root := err
	for {
		next := errors.Unwrap(root)
		if next == nil {
			break
		}
		root = next
	}
	return fmt.Sprintf("database error: %T", root)
}

// isDriverError は pgx / pgconn 由来のエラーを含むか
func isDriverError(err error) bool {
	for e := err; e != nil; e = errors.Unwrap(e) {
		name := strings.TrimPrefix(fmt.Sprintf("%T", e), "*")
		if strings.HasPrefix(name, "pgconn.") || strings.HasPrefix(name, "pgx.") ||
			strings.HasPrefix(name, "pgproto3.") || strings.HasPrefix(name, "pgtype.") {
			return true
		}
	}
	return false
}

const messageInternal = "内部エラー"

func generateErr(err error, text string, code failure.StringCode) error {
	if err == nil {
		err = errors.New(text)
	}
	return failure.Translate(err, code,
		failure.Message(text),
	)
}

func InvalidInputErr(err error) error {
	return generateErr(err, "入力が不正", CodeInvalidInput)
}

func InvalidCredentialsErr() error {
	return generateErr(nil, "パスワードが違う", CodeInvalidCredentials)
}

func UnauthorizedErr(err error) error {
	return generateErr(err, "ログインが必要", CodeUnauthorized)
}

func TooManyRequestsErr() error {
	return generateErr(nil, "試行回数の上限", CodeTooManyRequests)
}

func NotFoundErr() error {
	return generateErr(nil, "対象が見つからない", CodeNotFound)
}

func MethodNotAllowedErr() error {
	return generateErr(nil, "許可されていないメソッド", CodeMethodNotAllowed)
}

// UnknownServerErr は予期しないエラーを internal_error で包む
func UnknownServerErr(err error) error {
	if err == nil {
		return nil
	}
	return generateErr(err, messageInternal, CodeInternal)
}

// UnknownDBInRepositoryErr はリポジトリ層の DB エラーを包む
func UnknownDBInRepositoryErr(err error) error {
	return UnknownServerErr(err)
}

// DBDuplicateEntryErr は一意制約違反
func DBDuplicateEntryErr(err error) error {
	return generateErr(err, "重複したデータ", CodeDBDuplicateEntry)
}

// DBRecordNotFoundErr は対象行が無いとき (サービス層で変換する)
func DBRecordNotFoundErr(err error) error {
	return generateErr(err, "対象のデータなし", CodeDBRecordNotFound)
}

// DBCommitErr はコミット失敗
func DBCommitErr(err error) error {
	return UnknownServerErr(err)
}
