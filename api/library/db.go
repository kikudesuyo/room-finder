package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// IDB はリポジトリ層が使うトランザクション内外共通の入口。
// *gorm.DB (通常の接続も Begin したトランザクションも) がそのまま満たす。
type IDB interface {
	Session(config *gorm.Session) *gorm.DB
	Begin(opts ...*sql.TxOptions) *gorm.DB
}

// NewSession は呼び出しごとに条件を持ち越さない新しい検索用 DB を返す
func NewSession(db IDB) *gorm.DB {
	return db.Session(&gorm.Session{NewDB: true})
}

var db *gorm.DB

// SetDBForTest はテスト中だけ使う DB を設定し、元に戻す関数を返す
func SetDBForTest(testDB *gorm.DB) func() {
	previous := db
	db = testDB
	return func() { db = previous }
}

// InitDB は DATABASE_URL で接続する。URL はエラーにも出さない
func InitDB() error {
	dsn := Env("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}
	gormDB, err := OpenDB(dsn)
	if err != nil {
		return err
	}
	db = gormDB
	return nil
}

// OpenDB は gorm で接続して ping する
func OpenDB(dsn string) (*gorm.DB, error) {
	// Neon の接続プーラーは実行計画を接続に残すので、列を足すと古い計画が
	// 失敗する (pg 0A000)。準備済みステートメントを使わない
	gormDB, err := gorm.Open(postgres.New(postgres.Config{DSN: dsn, PreferSimpleProtocol: true}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, errors.New("open database failed")
	}
	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	if err := sqlDB.Ping(); err != nil {
		return nil, errors.New("ping database failed")
	}
	return gormDB, nil
}

// GetDB はコンテキスト付きの DB を返す
func GetDB(ctx context.Context) IDB {
	if ctx == nil {
		ctx = context.Background()
	}
	return db.WithContext(ctx)
}
