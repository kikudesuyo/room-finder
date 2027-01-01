# 設計

条件に合う賃貸の募集を AI が調べて MCP で記録し、本人が画面で見て絞り込む。利用者は 1 人。
手本は [economEye](https://github.com/kikudesuyo/economEye) (同じ層の分け方、応答形式、デプロイ)。

```text
AI クライアント ──MCP──┐
ブラウザ ── Cloudflare Workers (SvelteKit) ── /api/* を中継 ──> Cloud Run (Go) ──> Neon
```

- 掲載元の取得は AI クライアント側が行う。サーバーはクロールも LLM 呼び出しもしない
- 公開先 https://room-finder.kikudesuyo.dev (workers.dev は無効)
- GCP `room-finder-505116` / `asia-northeast1`、Cloud Run サービス `room-finder-api`、Artifact Registry `room-finder`
- リポジトリは公開。物件データや検索条件の実データはコミットしない

## 環境変数 (すべて Secret Manager、同名)

| 名前 | 用途 |
| --- | --- |
| DATABASE_URL | Neon の pooler 接続 |
| APP_PASSWORD | 画面のログイン。12 文字未満なら誰もログインできない |
| JWT_SECRET | セッション Cookie の署名。32 バイト以上 |
| MCP_TOKEN | MCP の Bearer トークン。32 バイト未満なら MCP は 404 |

PORT は Cloud Run が渡す。ローカルは 8082、画面は 5174。

## DB

既存の 2 つのマイグレーションは変えず、新しいマイグレーションを足す。

- `search_profiles`: 文章は作成後に変更不可。条件を変えるときは新しい行を作り、古い行の `archived_at` を入れて非表示にする。同じ URL に付けた印は新しい条件にも引き継ぐ。`name` は画面の呼び名「リスト」の名前で、後から直せる
- `rental_offers`:
  - `captured_at` を `last_checked_at` に改名
  - `first_seen_at timestamptz NOT NULL DEFAULT now()` (既存行は同じ URL の中で最も古い captured_at)
  - `status text NOT NULL DEFAULT 'active'` (`active` / `ended`)
  - `mark text NOT NULL DEFAULT 'none'` (`none` / `interested` / `rejected`)
  - 一意制約を `(search_profile_id, source_url)` に変える。`source_offer_id` は NULL 可
  - 既存の重複 (同じ profile と URL) は、確認日時が最も新しい行を残して消す
  - 既存の `source` は URL のホストから正規化する (`homes` / `yahoo` / その他はホスト名)

`details` (jsonb) の `condition_checks: [{condition, matched, evidence}]` と `available_from` を API が取り出して返す。

## HTTP API

応答は economEye と同じ形式 (`meta`, `data` または `data_list`, `data_type`, 失敗は `error.code`)。
認証は Cookie `room_finder_session` (JWT、30 日、HttpOnly、SameSite=Lax、https では Secure)。
ログインの失敗は回数制限する (429 `too_many_requests`)。

| メソッドとパス | 本文 | data |
| --- | --- | --- |
| GET /api/health | | |
| POST /api/auth/login | `{password}` | `{authenticated: true}` |
| POST /api/auth/logout | | |
| GET /api/auth/me | | `{authenticated: true}`、未ログインは 401 |
| GET /api/searches | | data_list `Search` |
| POST /api/searches | `{name, prompt}` | 作った `Search` |
| POST /api/searches/{id}/replace | `{name, prompt}` | 条件が同じなら名前だけ直す。変われば新しい `Search` (古い条件は非表示) |
| GET /api/searches/{id}/offers | | data_list `Offer` (新しく見つかった順) |
| PUT /api/offers/{id}/mark | `{mark}` | `Offer` |
| /api/mcp | MCP (Streamable HTTP、ステートレス) | |

`Search`: `{id, prompt, created_at, active_count, total_count, last_checked_at|null}`

`Offer`:

```text
id, search_id (number)
source, source_url (string)
name, address, room_layout, floor, direction, real_estate_company, available_from (string|null)
rent_yen, management_fee_yen, deposit_yen, key_money_yen, built_year, area_square_meters (number|null)
access  [{line, station, walk_minutes}]
amenities  [string]
checks  [{condition, matched, evidence}]
exterior_image_url, floor_plan_image_url (string|null、掲載元の画像の URL。画像は保存しない)
status  "active"|"ended"
mark    "none"|"interested"|"rejected"
first_seen_at, last_checked_at (RFC3339)
```

## MCP ツール

| 名前 | 内容 |
| --- | --- |
| list_searches | 検索条件の一覧 |
| create_search | `prompt` で検索条件を作る (利用者が頼んだときだけ) |
| list_offers | `search_id` の募集。`mark` と `status` も返す。`rejected` は再提案しない |
| record_offers | `search_id` と `offers[]` (50 件まで)。同じ URL は更新し、`status` を `active` に戻す。`mark` は変えない。全 check が `matched` かつ `evidence` があるものだけ受け付ける |
| mark_ended | `offer_ids[]` を掲載終了にする |

`source_url` は https のみ。`source` はサーバーが URL から決める。クエリとフラグメントは URL の同一判定前に落とす。

## 画面

- `/login`: パスワードのみ
- `/`: 検索条件ごとに表示 (複数あれば切り替え。指定がなければ最新の条件)
  - 絞り込み: 掲載中 (既定) / 気になる / 見送り / 掲載終了、最寄り駅ごとのエリア
  - 並び: おすすめ順 (既定) / 駅別 / 安い順 / 広い順 / 新着順
  - おすすめ順は同じ条件の掲載中の中で、家賃 40、広さ 25、築年 20、駅徒歩 15 の点数。確認が 14 日より古いものは 0.7 倍
  - おすすめ順では上位 3 件を「まず見る3件」として分ける
  - 1 件ごと: 合計家賃、順位、物件名 (掲載元へのリンク)、最寄り駅と徒歩、間取りなど、目立つ長所、詳細の開閉、気になる / 見送り
- 文言は短い名詞句にし、「。」やキャッチコピー風の言い回しを使わない
- スマートフォン幅を主に考える

## 画面の分け方

- `/` は候補を見るだけ (リストの切り替え、絞り込み、並び替え)
- `/lists` はリストの一覧、`/lists/new` は追加、`/lists/{id}` は編集
- 共通の部品は `web/src/lib/components/ui/` に置く
