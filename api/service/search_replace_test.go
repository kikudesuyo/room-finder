package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/service"
	"github.com/kikudesuyo/room-finder/api/testutil"
)

func TestReplaceSearch(t *testing.T) {
	testutil.NewDB(t)
	ctx := context.Background()
	old, err := service.CreateSearch(ctx, "a", "old")
	if err != nil {
		t.Fatal(err)
	}
	offer := []entity.OfferInput{{SourceURL: "https://example.com/a",
		Checks: []entity.CheckInput{{Condition: "c", Matched: true, Evidence: "e"}}}}
	res, err := service.RecordOffers(ctx, old.ID, offer, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetMark(ctx, res.OfferIDs[0], entity.MarkRejected); err != nil {
		t.Fatal(err)
	}

	next, err := service.ReplaceSearch(ctx, old.ID, "", " new ")
	if err != nil {
		t.Fatal(err)
	}
	list, err := service.ListSearches(ctx)
	if err != nil || len(list) != 1 || list[0].ID != next.ID || list[0].Prompt != "new" {
		t.Fatalf("only the new search must remain: %v %v", list, err)
	}
	if _, err := service.ReplaceSearch(ctx, old.ID, "", "again"); err == nil {
		t.Fatal("archived search must not be replaced")
	}
	if _, err := service.RecordOffers(ctx, old.ID, offer, time.Now()); err == nil {
		t.Fatal("archived search must not accept offers")
	}
	if _, err := service.RecordOffers(ctx, next.ID, offer, time.Now()); err != nil {
		t.Fatal(err)
	}
	offers, err := service.ListOffers(ctx, next.ID)
	if err != nil || len(offers) != 1 || offers[0].Mark != entity.MarkRejected {
		t.Fatalf("mark must be carried over: %v %v", offers, err)
	}

	renamed, err := service.ReplaceSearch(ctx, next.ID, "b", "new")
	if err != nil || renamed.ID != next.ID || renamed.Name != "b" || renamed.TotalCount != 1 || next.Name != "a" {
		t.Fatalf("renaming must keep the list and its offers: %v %v", renamed, err)
	}
}
