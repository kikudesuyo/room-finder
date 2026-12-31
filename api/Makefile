.PHONY: build dev test

build:
	go build -o ./app .

# リポジトリ直下の .env (.env.example を参照) を読んで起動する
dev:
	set -a; . ../.env; set +a; go run .

test:
	go test ./...
