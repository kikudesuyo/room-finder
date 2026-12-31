package service

import (
	"context"
	"testing"

	"github.com/kikudesuyo/room-finder/api/testutil"
)

// 古い形の行 (重複 URL、ばらばらの source) を新しいマイグレーションで整える
func TestMigrationDedupeAndBackfill(t *testing.T) {
	db := testutil.NewEmptyDB(t)
	files := testutil.MigrationFiles(t)
	testutil.ApplyMigration(t, db, files[0])
	testutil.ApplyMigration(t, db, files[1])

	if err := db.Exec(`
INSERT INTO search_profiles (initial_prompt, required_conditions) VALUES ('p', '{}'), ('q', '{}');
INSERT INTO rental_offers (search_profile_id, source, source_offer_id, source_url, name, details, access, amenities, captured_at) VALUES
 (1, 'lifullhomes', '1', 'https://www.homes.co.jp/a/', 'old', '{}', '[]', '[]', '2026-01-01Z'),
 (1, 'lifull_homes', '2', 'https://www.homes.co.jp/a/?x=1', 'newest',
  '{"available_from":"即時","condition_checks":[{"condition":"c","matched":true,"evidence":"e"}]}', '[{"station":"S","walk_minutes":5}]', '["a"]', '2026-03-01Z'),
 (1, 'LIFULL HOME’S', '3', 'https://WWW.homes.co.jp/a/#top', 'middle', '{}', '[]', '[]', '2026-02-01Z'),
 (2, 'LIFULL HOME’S', '4', 'https://www.homes.co.jp/a/', 'other profile', '{}', '[]', '[]', '2026-02-01Z'),
 (1, 'Yahoo!不動産 / CHINTAI', '5', 'http://realestate.yahoo.co.jp/b', 'yahoo', '{"condition_checks":"x"}', '["x"]', '{}', '2026-02-01Z'),
 (1, 'サイト', '6', 'https://suumo.jp/c', 'other', '{}', '[]', '[]', '2026-02-01Z');
`).Error; err != nil {
		t.Fatal(err)
	}
	for _, f := range files[2:] {
		testutil.ApplyMigration(t, db, f)
	}

	offers, err := ListOffers(context.Background(), 1)
	if err != nil || len(offers) != 3 {
		t.Fatalf("%+v %v", offers, err)
	}
	got := map[string]string{}
	for _, o := range offers {
		got[o.SourceURL] = o.Source + " " + *o.Name + " " + o.FirstSeenAt + " " + o.LastCheckedAt + " " + o.Status + " " + o.Mark
		if o.SourceURL == "https://www.homes.co.jp/a/" && (len(o.Checks) != 1 || *o.AvailableFrom != "即時" || len(o.Access) != 1) {
			t.Fatalf("%+v", o)
		}
	}
	for url, want := range map[string]string{
		"https://www.homes.co.jp/a/":       "homes newest 2026-01-01T00:00:00Z 2026-03-01T00:00:00Z active none",
		"https://realestate.yahoo.co.jp/b": "yahoo yahoo 2026-02-01T00:00:00Z 2026-02-01T00:00:00Z active none",
		"https://suumo.jp/c":               "suumo.jp other 2026-02-01T00:00:00Z 2026-02-01T00:00:00Z active none",
	} {
		if got[url] != want {
			t.Errorf("%s: %q", url, got[url])
		}
	}
	if other, err := ListOffers(context.Background(), 2); err != nil || len(other) != 1 {
		t.Fatal(other, err)
	}
	// 検索条件は変更できないまま
	if db.Exec("UPDATE search_profiles SET initial_prompt = 'z'").Error == nil {
		t.Fatal("search profile updated")
	}
}
