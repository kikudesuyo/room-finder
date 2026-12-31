package repository

import (
	"time"

	"gorm.io/gorm"

	"github.com/kikudesuyo/room-finder/api/entity"
	"github.com/kikudesuyo/room-finder/api/library"
)

// ListOffers は新しく見つかった順
func ListOffers(db library.IDB, searchID int64) ([]entity.DBOffer, error) {
	var rows []entity.DBOffer
	err := library.NewSession(db).Raw(
		"SELECT * FROM rental_offers WHERE search_profile_id = ? ORDER BY first_seen_at DESC, id DESC", searchID,
	).Scan(&rows).Error
	return rows, handleDatabaseError(err)
}

// UpsertValues は 1 件の記録に使う値。JSON は文字列で渡す
type UpsertValues struct {
	SearchID  int64
	Source    string
	Input     entity.OfferInput
	Access    string
	Amenities string
	Details   string
	CheckedAt time.Time
}

// 同じ URL があれば更新する。省略された項目は残し、status は active に戻し、mark と first_seen_at は変えない
const upsertOffer = `
INSERT INTO rental_offers AS o (
    search_profile_id, source, source_url, name, address, room_layout, floor, direction, real_estate_company,
    rent_yen, management_fee_yen, deposit_yen, key_money_yen, built_year, area_square_meters,
    access, amenities, details, first_seen_at, last_checked_at, exterior_image_url, floor_plan_image_url, mark
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?::jsonb, ?::jsonb, ?::jsonb, ?, ?, ?, ?,
    COALESCE((SELECT mark FROM rental_offers WHERE source_url = ? AND mark <> 'none' ORDER BY id DESC LIMIT 1), 'none'))
ON CONFLICT (search_profile_id, source_url) DO UPDATE SET
    source = excluded.source,
    name = COALESCE(excluded.name, o.name),
    address = COALESCE(excluded.address, o.address),
    room_layout = COALESCE(excluded.room_layout, o.room_layout),
    floor = COALESCE(excluded.floor, o.floor),
    direction = COALESCE(excluded.direction, o.direction),
    real_estate_company = COALESCE(excluded.real_estate_company, o.real_estate_company),
    rent_yen = COALESCE(excluded.rent_yen, o.rent_yen),
    management_fee_yen = COALESCE(excluded.management_fee_yen, o.management_fee_yen),
    deposit_yen = COALESCE(excluded.deposit_yen, o.deposit_yen),
    key_money_yen = COALESCE(excluded.key_money_yen, o.key_money_yen),
    built_year = COALESCE(excluded.built_year, o.built_year),
    area_square_meters = COALESCE(excluded.area_square_meters, o.area_square_meters),
    access = CASE WHEN excluded.access = '[]'::jsonb THEN o.access ELSE excluded.access END,
    amenities = CASE WHEN excluded.amenities = '[]'::jsonb THEN o.amenities ELSE excluded.amenities END,
    details = o.details || excluded.details,
    exterior_image_url = COALESCE(excluded.exterior_image_url, o.exterior_image_url),
    floor_plan_image_url = COALESCE(excluded.floor_plan_image_url, o.floor_plan_image_url),
    last_checked_at = excluded.last_checked_at,
    status = 'active'
RETURNING id, (xmax = 0) AS created`

// UpsertOffer は記録して id と、新規かを返す
func UpsertOffer(tx *gorm.DB, v UpsertValues) (int64, bool, error) {
	in := v.Input
	var res struct {
		ID      int64
		Created bool
	}
	err := library.NewSession(tx).Raw(upsertOffer,
		v.SearchID, v.Source, in.SourceURL, in.Name, in.Address, in.RoomLayout, in.Floor, in.Direction, in.RealEstateCompany,
		in.RentYen, in.ManagementFeeYen, in.DepositYen, in.KeyMoneyYen, in.BuiltYear, in.AreaSquareMeters,
		v.Access, v.Amenities, v.Details, v.CheckedAt, v.CheckedAt, in.ExteriorImageURL, in.FloorPlanImageURL, in.SourceURL,
	).Scan(&res).Error
	return res.ID, res.Created, handleDatabaseError(err)
}

// UpdateMark は印を変える。対象が無ければ db_record_not_found
func UpdateMark(db library.IDB, id int64, mark string) (*entity.DBOffer, error) {
	var row entity.DBOffer
	res := library.NewSession(db).Raw("UPDATE rental_offers SET mark = ? WHERE id = ? RETURNING *", mark, id).Scan(&row)
	if res.Error != nil {
		return nil, handleDatabaseError(res.Error)
	}
	if row.ID == 0 {
		return nil, handleDatabaseError(gorm.ErrRecordNotFound)
	}
	return &row, nil
}

// MarkEnded は掲載終了にして、更新できた id を返す
func MarkEnded(db library.IDB, ids []int64, now time.Time) ([]int64, error) {
	var updated []int64
	err := library.NewSession(db).Raw(
		"UPDATE rental_offers SET status = 'ended', last_checked_at = ? WHERE id IN ? RETURNING id", now, ids,
	).Scan(&updated).Error
	return updated, handleDatabaseError(err)
}
