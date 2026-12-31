-- 条件の変更は「新しい行を作り、古い行を非表示にする」。文章は書き換えないまま、archived_at だけ更新できるようにする
ALTER TABLE search_profiles ADD COLUMN archived_at TIMESTAMPTZ;

-- name は画面の切り替えに出す名前。文章と違って、後から直せる
ALTER TABLE search_profiles ADD COLUMN name TEXT NOT NULL DEFAULT '';

CREATE OR REPLACE FUNCTION prevent_search_profile_update() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.id = OLD.id
        AND NEW.initial_prompt = OLD.initial_prompt
        AND NEW.required_conditions = OLD.required_conditions
        AND NEW.created_at = OLD.created_at THEN
        RETURN NEW;
    END IF;
    RAISE EXCEPTION 'search profiles are immutable';
END;
$$;
