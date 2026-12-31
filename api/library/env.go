package library

import "os"

// Env は環境変数を返す。使う変数は DATABASE_URL, APP_PASSWORD, JWT_SECRET, MCP_TOKEN (と Cloud Run の PORT) だけ
func Env(name string) string {
	return os.Getenv(name)
}
