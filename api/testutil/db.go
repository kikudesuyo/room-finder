// Package testutil はテスト用の補助。DB が要るテストは TEST_DATABASE_URL があるときだけ動く。
package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/kikudesuyo/room-finder/api/library"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewDB は使い捨てスキーマを作って sql/migrations を適用し、そのスキーマだけを見る DB を
// library にも設定して返す。スキーマはテスト終了時に消す。TEST_DATABASE_URL が無ければ skip する。
// 接続先 URL は出力しない。
func NewDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := NewEmptyDB(t)
	for _, f := range MigrationFiles(t) {
		ApplyMigration(t, db, f)
	}
	return db
}

// NewEmptyDB はマイグレーションを適用していない NewDB
func NewEmptyDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()

	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("parse TEST_DATABASE_URL failed")
	}
	admin, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal("connect to test database failed")
	}

	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	schema := "t_" + hex.EncodeToString(buf)
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		_ = admin.Close(ctx)
		t.Fatal("create schema failed")
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close(context.Background())
	})

	cfg.RuntimeParams["search_path"] = schema
	sqlDB := stdlib.OpenDB(*cfg)
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal("open gorm failed")
	}

	t.Cleanup(library.SetDBForTest(db))
	return db
}

// MigrationFiles は sql/migrations のファイルを適用順に返す
func MigrationFiles(t *testing.T) []string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(file), "..", "..", "sql", "migrations")
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("list migrations: %v", err)
	}
	sort.Strings(files)
	return files
}

// ApplyMigration はマイグレーションのファイルを 1 つ適用する
func ApplyMigration(t *testing.T, db *gorm.DB, path string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if err := db.Exec(string(b)).Error; err != nil {
		t.Fatalf("apply %s failed: %v", filepath.Base(path), err)
	}
}
