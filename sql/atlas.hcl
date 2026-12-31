variable "database_url" {
  type    = string
  default = getenv("DATABASE_URL")
}

env "local" {
  url     = var.database_url
  dev     = "docker://postgres/18/dev?search_path=public"
  schemas = ["public"]

  migration {
    dir = "file://migrations"
  }
}

# 本番 / テスト用ブランチ。DATABASE_URL は direct 接続 (-pooler なし) を渡す
env "remote" {
  url     = "${var.database_url}&search_path=public"
  dev     = "docker://postgres/18/dev?search_path=public"
  schemas = ["public"]

  migration {
    dir = "file://migrations"
  }
}
