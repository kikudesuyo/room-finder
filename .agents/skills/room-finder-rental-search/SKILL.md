---
name: room-finder-rental-search
description: "賃貸物件を掲載元で調べ、条件に合うものを Room Finder の MCP で記録する。"
---

# Room Finder 物件検索

Room Finder の MCP サーバー (`https://room-finder.kikudesuyo.dev/api/mcp`) を使う。API や DB を直接触らない。

## 手順

1. `list_searches` で検索条件を確認する。条件を勝手に緩めない
2. `list_offers` で記録済みの募集を確認する。`mark` が `rejected` のものは再提案しない
3. 記録済みで `active` の募集は掲載元の詳細ページを開き直す。掲載終了や入居済みは `mark_ended`
4. 掲載元の検索フィルタを先に適用してから、新しい候補を集める
5. 詳細ページで必須条件を 1 つずつ根拠の文章付きで確認する。不明、空室状況が分からないものは不一致
6. 全条件を満たすものだけを `record_offers` で記録する。建物の外観 (`exterior_image_url`) と間取り図 (`floor_plan_image_url`) の画像 URL も入れる。無ければ省略し、別の画像で代用しない
7. 確認件数、記録件数、掲載終了件数、未確認の残りを分けて報告する

## 注意

- 掲載元の利用規約と robots.txt に反する取得をしない。間隔を空けて開く
- 掲載元に無い情報を推測で埋めない
- 通信が切れて確認できなかった分は「該当なし」と報告しない
