-- 募集を URL 単位で 1 件にまとめ、掲載状況と利用者の印を持たせる (docs/design.md)

ALTER TABLE rental_offers RENAME COLUMN captured_at TO last_checked_at;

ALTER TABLE rental_offers
    ADD COLUMN first_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    ADD COLUMN status TEXT NOT NULL DEFAULT 'active'
        CONSTRAINT rental_offers_status_check CHECK (status IN ('active', 'ended')),
    ADD COLUMN mark TEXT NOT NULL DEFAULT 'none'
        CONSTRAINT rental_offers_mark_check CHECK (mark IN ('none', 'interested', 'rejected'));

ALTER TABLE rental_offers ALTER COLUMN source_offer_id DROP NOT NULL;

-- 新しい一意制約より先に、古い制約が URL の正規化を妨げないように外す
DROP INDEX rental_offers_profile_source_offer_id_idx;

-- API と同じ形に URL をそろえる: クエリとフラグメントを落とし、https、ホストは小文字
UPDATE rental_offers
SET source_url = regexp_replace(source_url, '[?#].*$', '');

UPDATE rental_offers
SET source_url = 'https://'
    || lower(regexp_replace(substring(source_url FROM '^[A-Za-z]+://([^/]*)'), ':(443|80)$', ''))
    || regexp_replace(source_url, '^[A-Za-z]+://[^/]*', '')
WHERE source_url ~* '^https?://[^/]+';

-- 掲載元の名前は表記がばらばらなので、URL のホストから決め直す
UPDATE rental_offers AS o
SET source = CASE
        WHEN h.host ~ '(^|\.)homes\.co\.jp$' THEN 'homes'
        WHEN h.host ~ '(^|\.)realestate\.yahoo\.co\.jp$' THEN 'yahoo'
        ELSE h.host
    END
FROM (
    SELECT id, substring(source_url FROM '^https://([^/:]+)') AS host
    FROM rental_offers
) AS h
WHERE h.id = o.id AND h.host IS NOT NULL;

UPDATE rental_offers AS o
SET first_seen_at = f.first_seen_at
FROM (
    SELECT search_profile_id, source_url, min(last_checked_at) AS first_seen_at
    FROM rental_offers
    GROUP BY search_profile_id, source_url
) AS f
WHERE f.search_profile_id = o.search_profile_id AND f.source_url = o.source_url;

-- 同じ条件と URL の重複は、確認日時が最も新しい行を残す
DELETE FROM rental_offers
WHERE id IN (
    SELECT id
    FROM (
        SELECT id, row_number() OVER (
            PARTITION BY search_profile_id, source_url
            ORDER BY last_checked_at DESC, id DESC
        ) AS n
        FROM rental_offers
    ) AS ranked
    WHERE n > 1
);

CREATE UNIQUE INDEX rental_offers_profile_source_url_idx
    ON rental_offers (search_profile_id, source_url);
