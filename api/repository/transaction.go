package repository

import (
	"errors"

	"github.com/kikudesuyo/room-finder/api/library"
	"github.com/kikudesuyo/room-finder/api/xerror"
	"gorm.io/gorm"
)

// BeginTx はトランザクションを始める。終わらせるのはサービス層 (CommitTx / RollbackTx)
func BeginTx(db library.IDB) *gorm.DB {
	return db.Begin()
}

// CommitTx はコミットする
func CommitTx(tx *gorm.DB) error {
	if err := tx.Commit().Error; err != nil {
		return xerror.DBCommitErr(errors.New(xerror.DBErrorSummary(err)))
	}
	return nil
}

// RollbackTx は defer で呼ぶ。コミット後に呼んでも害は無い
func RollbackTx(tx *gorm.DB) {
	_ = tx.Rollback().Error
}
