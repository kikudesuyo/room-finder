package service

import (
	"context"
	"testing"
	"time"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/testutil"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

func offer(url string) entity.OfferInput {
	return entity.OfferInput{SourceURL: url, Checks: []entity.CheckInput{{Condition: "c", Matched: true, Evidence: "e"}}}
}

func TestRecordOffersUpsert(t *testing.T) {
	testutil.NewDB(t)
	ctx := context.Background()
	search, err := CreateSearch(ctx, "", " 条件 ")
	if err != nil || search.Prompt != "条件" || search.LastCheckedAt != nil {
		t.Fatal(search, err)
	}

	first := offer("https://www.homes.co.jp/room/1/?a=1")
	name, from, rent, area, built, walk := "A", "即時", int64(80000), 25.5, 2015, 5
	first.Name, first.AvailableFrom, first.RentYen, first.AreaSquareMeters, first.BuiltYear = &name, &from, &rent, &area, &built
	first.Access = []entity.AccessInput{{Line: "L", Station: "S", WalkMinutes: &walk}}
	first.Amenities = []string{"a"}
	bad := offer("https://example.com/bad")
	bad.Checks[0].Matched = false

	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	res, err := RecordOffers(ctx, search.ID, []entity.OfferInput{first, bad}, t0)
	if err != nil || res.Created != 1 || res.Updated != 0 || len(res.Rejected) != 1 || res.Rejected[0].Index != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	id := res.OfferIDs[0]
	if _, err := SetMark(ctx, id, entity.MarkRejected); err != nil {
		t.Fatal(err)
	}
	if end, err := MarkEnded(ctx, []int64{id, 999, 999}, t0); err != nil || len(end.EndedIDs) != 1 || len(end.NotFoundIDs) != 1 {
		t.Fatalf("%+v %v", end, err)
	}
	if s, _ := ListSearches(ctx); s[0].ActiveCount != 0 || s[0].TotalCount != 1 {
		t.Fatalf("%+v", s)
	}

	again := offer("https://www.homes.co.jp/room/1/#x")
	newRent := int64(78000)
	again.RentYen = &newRent
	t1 := t0.Add(24 * time.Hour)
	res, err = RecordOffers(ctx, search.ID, []entity.OfferInput{again, again}, t1)
	if err != nil || res.Created != 0 || res.Updated != 1 || res.OfferIDs[0] != id {
		t.Fatalf("%+v %v", res, err)
	}

	offers, err := ListOffers(ctx, search.ID)
	if err != nil || len(offers) != 1 {
		t.Fatal(offers, err)
	}
	o := offers[0]
	if o.Status != entity.StatusActive || o.Mark != entity.MarkRejected || o.Source != "homes" ||
		o.SourceURL != "https://www.homes.co.jp/room/1/" || *o.RentYen != newRent || *o.Name != name ||
		*o.AvailableFrom != from || *o.AreaSquareMeters != area || *o.BuiltYear != built ||
		len(o.Access) != 1 || *o.Access[0].WalkMinutes != walk || len(o.Amenities) != 1 || len(o.Checks) != 1 ||
		o.FirstSeenAt != "2026-01-01T00:00:00Z" || o.LastCheckedAt != "2026-01-02T00:00:00Z" {
		t.Fatalf("%+v", o)
	}
	if s, _ := ListSearches(ctx); s[0].ActiveCount != 1 || *s[0].LastCheckedAt != "2026-01-02T00:00:00Z" {
		t.Fatalf("%+v", s)
	}

	// 新しく見つかった順
	if _, err := RecordOffers(ctx, search.ID, []entity.OfferInput{offer("https://suumo.jp/2")}, t1); err != nil {
		t.Fatal(err)
	}
	if offers, _ = ListOffers(ctx, search.ID); offers[0].Source != "suumo.jp" {
		t.Fatalf("%+v", offers)
	}

	if _, err := RecordOffers(ctx, search.ID, make([]entity.OfferInput, entity.MaxOffersPerRecord+1), t1); !xerror.Is(err, xerror.CodeInvalidInput) {
		t.Fatal(err)
	}
	if _, err := RecordOffers(ctx, 999, nil, t1); !xerror.Is(err, xerror.CodeNotFound) {
		t.Fatal(err)
	}
	if _, err := SetMark(ctx, 999, entity.MarkNone); !xerror.Is(err, xerror.CodeNotFound) {
		t.Fatal(err)
	}
}
