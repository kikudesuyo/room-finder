-- 外観と間取りの画像。画像は保存せず、掲載元の URL だけを持つ
ALTER TABLE rental_offers
    ADD COLUMN exterior_image_url TEXT,
    ADD COLUMN floor_plan_image_url TEXT;
