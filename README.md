# Room Finder

条件に合う賃貸の募集を AI が調べて記録し、画面で絞り込むアプリ

## 構成

- `api/` Go (chi, gorm) の API と MCP サーバー。Cloud Run
- `web/` SvelteKit。Cloudflare Workers。`/api/*` を Cloud Run へ中継する
- `sql/` Atlas のマイグレーション (PostgreSQL、Neon)
- `docs/design.md` スキーマ、API、MCP の仕様

公開先: https://room-finder.kikudesuyo.dev

## MCP

```bash
claude mcp add --transport http room-finder https://room-finder.kikudesuyo.dev/api/mcp \
  --header "Authorization: Bearer $(gcloud secrets versions access latest --secret=MCP_TOKEN --project room-finder-505116)"
```

検索の手順は `.agents/skills/room-finder-rental-search/SKILL.md`

## ログインのパスワード設定

12 文字以上を設定するとログインできる。下のコマンドは生成した値をクリップボードにも残す

```bash
openssl rand -base64 18 | tr -d '\n' | tee >(pbcopy) | gcloud secrets versions add APP_PASSWORD --data-file=- --project room-finder-505116
```

## 運用

- main への push で `deploy-api.yml` がマイグレーション、イメージのビルド、Cloud Run のデプロイを行う (GitHub Actions + WIF)
- 機密値は Secret Manager の DATABASE_URL、APP_PASSWORD、JWT_SECRET、MCP_TOKEN
- web は `cd web && pnpm run deploy`

## 開発

```bash
docker compose up -d
cd sql && atlas migrate apply --env local
cd api && go test ./...   # DB が要るテストは TEST_DATABASE_URL を指定したときだけ動く
cd web && pnpm install && pnpm run dev
```
