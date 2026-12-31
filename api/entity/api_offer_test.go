package entity

import (
	"strings"
	"testing"
)

func TestNormalizeSourceURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://WWW.Homes.co.jp:443/chintai/room/a/?utm=1#top": "https://www.homes.co.jp/chintai/room/a/",
		" https://example.com/p? ":                              "https://example.com/p",
		"HTTPS://example.com/p":                                 "https://example.com/p",
	} {
		if got, err := NormalizeSourceURL(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "http://example.com/a", "javascript:alert(1)", "https:///a", "https://u:p@example.com/", "/a", "https:example.com", "https://example.com/" + strings.Repeat("a", 2000)} {
		if _, err := NormalizeSourceURL(in); err == nil {
			t.Errorf("accepted %q", in)
		}
	}
}

func TestSourceOf(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.homes.co.jp/a":        "homes",
		"https://homes.co.jp/a":            "homes",
		"https://realestate.yahoo.co.jp/a": "yahoo",
		"https://suumo.jp/a":               "suumo.jp",
		"https://nothomes.co.jp/a":         "nothomes.co.jp",
	} {
		if got := SourceOf(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestOfferInputNormalize(t *testing.T) {
	valid := func() OfferInput {
		return OfferInput{SourceURL: "https://example.com/1", Checks: []CheckInput{{Condition: "c", Matched: true, Evidence: "e"}}}
	}
	ok := valid()
	if err := ok.Normalize(); err != nil {
		t.Fatal(err)
	}
	neg, zero, year, walk, nul := int64(-1), 0.0, 1000, -1, "a\x00"
	for name, edit := range map[string]func(*OfferInput){
		"no url":       func(o *OfferInput) { o.SourceURL = "" },
		"no checks":    func(o *OfferInput) { o.Checks = nil },
		"unmatched":    func(o *OfferInput) { o.Checks = append(o.Checks, CheckInput{Condition: "d", Evidence: "e"}) },
		"no evidence":  func(o *OfferInput) { o.Checks[0].Evidence = " " },
		"no condition": func(o *OfferInput) { o.Checks[0].Condition = "" },
		"rent":         func(o *OfferInput) { o.RentYen = &neg },
		"area":         func(o *OfferInput) { o.AreaSquareMeters = &zero },
		"year":         func(o *OfferInput) { o.BuiltYear = &year },
		"walk":         func(o *OfferInput) { o.Access = []AccessInput{{WalkMinutes: &walk}} },
		"nul":          func(o *OfferInput) { o.Name = &nul },
		"nul amenity":  func(o *OfferInput) { o.Amenities = []string{nul} },
	} {
		o := valid()
		edit(&o)
		if o.Normalize() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestNormalizeImageURL(t *testing.T) {
	in := func(u string) OfferInput {
		return OfferInput{SourceURL: "https://example.com/a", ExteriorImageURL: &u,
			Checks: []CheckInput{{Condition: "c", Matched: true, Evidence: "e"}}}
	}
	ok := in("https://img.example.com/image.php?file=1")
	if err := ok.Normalize(); err != nil || *ok.ExteriorImageURL != "https://img.example.com/image.php?file=1" {
		t.Fatalf("query must be kept: %v", err)
	}
	for _, u := range []string{"http://example.com/a.jpg", "javascript:alert(1)", "data:image/png;base64,AA"} {
		bad := in(u)
		if bad.Normalize() == nil {
			t.Errorf("%s must be rejected", u)
		}
	}
}
