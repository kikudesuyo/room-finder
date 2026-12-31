package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kikudesuyo/room-finder/api/xerror"
	"gorm.io/gorm"
)

const pgUniqueViolation = "23505"

// handleDatabaseError は DB のエラーを xerror に変換する
func handleDatabaseError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return xerror.DBRecordNotFoundErr(err)
	}
	var pgErr *pgconn.PgError
	// 元のエラー (pgconn の本文は host や user を含みうる) は持ち回らず、ログ用の要約だけを残す
	safe := errors.New(xerror.DBErrorSummary(err))
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return xerror.DBDuplicateEntryErr(safe)
	}
	return xerror.UnknownDBInRepositoryErr(safe)
}
