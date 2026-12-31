package service

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/library"
	"github.com/kikudesuyo/room-finder/api/repository"
	"github.com/kikudesuyo/room-finder/api/xerror"
)

// RejectedOffer は受け付けなかった募集と理由
type RejectedOffer struct {
	Index     int    `json:"index" jsonschema:"offers の中の位置 (0 始まり)"`
	SourceURL string `json:"source_url"`
	Reason    string `json:"reason"`
}

type RecordResult struct {
	Created  int             `json:"created" jsonschema:"新しく記録した件数"`
	Updated  int             `json:"updated" jsonschema:"同じ URL を更新した件数"`
	OfferIDs []int64         `json:"offer_ids"`
	Rejected []RejectedOffer `json:"rejected" jsonschema:"受け付けなかった募集"`
}

type EndResult struct {
	EndedIDs    []int64 `json:"ended_ids"`
	NotFoundIDs []int64 `json:"not_found_ids"`
}

func requireSearch(ctx context.Context, searchID int64) error {
	ok, err := repository.SearchExists(library.GetDB(ctx), searchID)
	if err != nil {
		return err
	}
	if !ok {
		return xerror.NotFoundErr()
	}
	return nil
}

func ListOffers(ctx context.Context, searchID int64) ([]entity.Offer, error) {
	if err := requireSearch(ctx, searchID); err != nil {
		return nil, err
	}
	rows, err := repository.ListOffers(library.GetDB(ctx), searchID)
	if err != nil {
		return nil, err
	}
	out := make([]entity.Offer, len(rows))
	for i, row := range rows {
		out[i] = toOffer(row)
	}
	return out, nil
}

// RecordOffers は条件を満たすものだけを記録する。不正な募集は rejected に理由を入れ、残りは記録する
func RecordOffers(ctx context.Context, searchID int64, inputs []entity.OfferInput, now time.Time) (*RecordResult, error) {
	if len(inputs) > entity.MaxOffersPerRecord {
		return nil, xerror.InvalidInputErr(errors.New("too many offers"))
	}
	if err := requireSearch(ctx, searchID); err != nil {
		return nil, err
	}
	res := &RecordResult{OfferIDs: []int64{}, Rejected: []RejectedOffer{}}

	tx := repository.BeginTx(library.GetDB(ctx))
	defer repository.RollbackTx(tx)
	for i, in := range inputs {
		if err := in.Normalize(); err != nil {
			res.Rejected = append(res.Rejected, RejectedOffer{Index: i, SourceURL: in.SourceURL, Reason: err.Error()})
			continue
		}
		values, err := upsertValues(searchID, in, now)
		if err != nil {
			return nil, xerror.UnknownServerErr(err)
		}
		id, created, err := repository.UpsertOffer(tx, values)
		if err != nil {
			return nil, err
		}
		// 同じ呼び出しに同じ URL があれば後の値で更新し、件数は 1 回だけ数える
		if slices.Contains(res.OfferIDs, id) {
			continue
		}
		res.OfferIDs = append(res.OfferIDs, id)
		if created {
			res.Created++
		} else {
			res.Updated++
		}
	}
	if err := repository.CommitTx(tx); err != nil {
		return nil, err
	}
	return res, nil
}

func upsertValues(searchID int64, in entity.OfferInput, now time.Time) (repository.UpsertValues, error) {
	access := make([]entity.Access, len(in.Access))
	for i, a := range in.Access {
		access[i] = entity.Access(a)
	}
	amenities := in.Amenities
	if amenities == nil {
		amenities = []string{}
	}
	checks := make([]entity.Check, len(in.Checks))
	for i, c := range in.Checks {
		checks[i] = entity.Check(c)
	}
	details := map[string]any{"condition_checks": checks}
	if in.AvailableFrom != nil {
		details["available_from"] = *in.AvailableFrom
	}

	v := repository.UpsertValues{SearchID: searchID, Source: entity.SourceOf(in.SourceURL), Input: in, CheckedAt: now}
	for _, f := range []struct {
		dst *string
		src any
	}{{&v.Access, access}, {&v.Amenities, amenities}, {&v.Details, details}} {
		b, err := json.Marshal(f.src)
		if err != nil {
			return v, err
		}
		*f.dst = string(b)
	}
	return v, nil
}

func SetMark(ctx context.Context, offerID int64, mark string) (*entity.Offer, error) {
	row, err := repository.UpdateMark(library.GetDB(ctx), offerID, mark)
	if err != nil {
		if xerror.Is(err, xerror.CodeDBRecordNotFound) {
			return nil, xerror.NotFoundErr()
		}
		return nil, err
	}
	o := toOffer(*row)
	return &o, nil
}

// maxEndedIDs は mark_ended の 1 回の上限
const maxEndedIDs = 200

func MarkEnded(ctx context.Context, ids []int64, now time.Time) (*EndResult, error) {
	if len(ids) == 0 || len(ids) > maxEndedIDs {
		return nil, xerror.InvalidInputErr(errors.New("offer_ids count"))
	}
	ended, err := repository.MarkEnded(library.GetDB(ctx), ids, now)
	if err != nil {
		return nil, err
	}
	res := &EndResult{EndedIDs: []int64{}, NotFoundIDs: []int64{}}
	res.EndedIDs = append(res.EndedIDs, ended...)
	slices.Sort(res.EndedIDs)
	for _, id := range ids {
		if !slices.Contains(ended, id) && !slices.Contains(res.NotFoundIDs, id) {
			res.NotFoundIDs = append(res.NotFoundIDs, id)
		}
	}
	return res, nil
}

func toOffer(row entity.DBOffer) entity.Offer {
	o := entity.Offer{
		ID: row.ID, SearchID: row.SearchProfileID, Source: row.Source, SourceURL: row.SourceURL,
		Name: row.Name, Address: row.Address, RoomLayout: row.RoomLayout, Floor: row.Floor, Direction: row.Direction,
		RealEstateCompany: row.RealEstateCompany,
		ExteriorImageURL:  row.ExteriorImageURL, FloorPlanImageURL: row.FloorPlanImageURL,
		RentYen: row.RentYen, ManagementFeeYen: row.ManagementFeeYen, DepositYen: row.DepositYen, KeyMoneyYen: row.KeyMoneyYen,
		BuiltYear: row.BuiltYear, AreaSquareMeters: row.AreaSquareMeters,
		Access: []entity.Access{}, Amenities: []string{}, Checks: []entity.Check{},
		Status: row.Status, Mark: row.Mark,
		FirstSeenAt: formatTime(row.FirstSeenAt), LastCheckedAt: formatTime(row.LastCheckedAt),
	}
	// 以前の取り込みの JSON は形がそろっていないので、読めない要素は飛ばす
	for _, raw := range jsonArray(row.Access) {
		var a struct {
			Line        string   `json:"line"`
			Station     string   `json:"station"`
			WalkMinutes *float64 `json:"walk_minutes"`
		}
		if json.Unmarshal(raw, &a) != nil {
			continue
		}
		access := entity.Access{Line: a.Line, Station: a.Station}
		if a.WalkMinutes != nil {
			w := int(*a.WalkMinutes)
			access.WalkMinutes = &w
		}
		o.Access = append(o.Access, access)
	}
	for _, raw := range jsonArray(row.Amenities) {
		var s string
		if json.Unmarshal(raw, &s) == nil && s != "" {
			o.Amenities = append(o.Amenities, s)
		}
	}
	var details map[string]json.RawMessage
	if json.Unmarshal(row.Details, &details) != nil {
		return o
	}
	for _, raw := range jsonArray(details["condition_checks"]) {
		var c entity.Check
		if json.Unmarshal(raw, &c) == nil && c.Condition != "" {
			o.Checks = append(o.Checks, c)
		}
	}
	var from string
	if json.Unmarshal(details["available_from"], &from) == nil && from != "" {
		o.AvailableFrom = &from
	}
	return o
}

func jsonArray(b []byte) []json.RawMessage {
	var a []json.RawMessage
	if json.Unmarshal(b, &a) != nil {
		return nil
	}
	return a
}
