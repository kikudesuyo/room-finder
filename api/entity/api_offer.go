package entity

import (
	"errors"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/kikudesuyo/room-finder/api/xerror"
)

const (
	StatusActive = "active"
	StatusEnded  = "ended"

	MarkNone       = "none"
	MarkInterested = "interested"
	MarkRejected   = "rejected"
)

const (
	// MaxOffersPerRecord は record_offers の 1 回の上限
	MaxOffersPerRecord = 50

	maxURLBytes   = 2000
	maxTextRunes  = 500
	maxProofRunes = 2000
	maxAccess     = 20
	maxAmenities  = 100
	maxChecks     = 30
	maxYen        = 1_000_000_000_000
	maxArea       = 999_999
)

// Offer は募集 1 件。時刻は RFC3339
type Offer struct {
	ID                int64    `json:"id"`
	SearchID          int64    `json:"search_id"`
	Source            string   `json:"source"`
	SourceURL         string   `json:"source_url"`
	Name              *string  `json:"name"`
	Address           *string  `json:"address"`
	RoomLayout        *string  `json:"room_layout"`
	Floor             *string  `json:"floor"`
	Direction         *string  `json:"direction"`
	RealEstateCompany *string  `json:"real_estate_company"`
	AvailableFrom     *string  `json:"available_from"`
	ExteriorImageURL  *string  `json:"exterior_image_url"`
	FloorPlanImageURL *string  `json:"floor_plan_image_url"`
	RentYen           *int64   `json:"rent_yen"`
	ManagementFeeYen  *int64   `json:"management_fee_yen"`
	DepositYen        *int64   `json:"deposit_yen"`
	KeyMoneyYen       *int64   `json:"key_money_yen"`
	BuiltYear         *int     `json:"built_year"`
	AreaSquareMeters  *float64 `json:"area_square_meters"`
	Access            []Access `json:"access"`
	Amenities         []string `json:"amenities"`
	Checks            []Check  `json:"checks"`
	Status            string   `json:"status"`
	Mark              string   `json:"mark"`
	FirstSeenAt       string   `json:"first_seen_at"`
	LastCheckedAt     string   `json:"last_checked_at"`
}

// Access は最寄り駅
type Access struct {
	Line        string `json:"line"`
	Station     string `json:"station"`
	WalkMinutes *int   `json:"walk_minutes"`
}

// Check は条件 1 つの判定と根拠
type Check struct {
	Condition string `json:"condition"`
	Matched   bool   `json:"matched"`
	Evidence  string `json:"evidence"`
}

type AccessInput struct {
	Line        string `json:"line,omitempty" jsonschema:"路線名"`
	Station     string `json:"station,omitempty" jsonschema:"駅名"`
	WalkMinutes *int   `json:"walk_minutes,omitempty" jsonschema:"駅から徒歩の分数"`
}

type CheckInput struct {
	Condition string `json:"condition,omitempty" jsonschema:"確認した条件"`
	Matched   bool   `json:"matched,omitempty" jsonschema:"条件を満たすと確認できたときだけ true"`
	Evidence  string `json:"evidence,omitempty" jsonschema:"掲載ページにある根拠の記載"`
}

// OfferInput は record_offers の 1 件。省略した項目は、記録済みの値を残す
type OfferInput struct {
	SourceURL         string        `json:"source_url,omitempty" jsonschema:"募集の詳細ページの https URL (必須)"`
	Name              *string       `json:"name,omitempty" jsonschema:"物件名"`
	Address           *string       `json:"address,omitempty" jsonschema:"住所"`
	RoomLayout        *string       `json:"room_layout,omitempty" jsonschema:"間取り。例 1K"`
	Floor             *string       `json:"floor,omitempty" jsonschema:"階。例 3階/10階建"`
	Direction         *string       `json:"direction,omitempty" jsonschema:"向き"`
	RealEstateCompany *string       `json:"real_estate_company,omitempty" jsonschema:"不動産会社"`
	AvailableFrom     *string       `json:"available_from,omitempty" jsonschema:"入居可能時期。例 即時"`
	ExteriorImageURL  *string       `json:"exterior_image_url,omitempty" jsonschema:"建物の外観写真の https URL (掲載ページの画像)"`
	FloorPlanImageURL *string       `json:"floor_plan_image_url,omitempty" jsonschema:"間取り図の https URL (掲載ページの画像)"`
	RentYen           *int64        `json:"rent_yen,omitempty" jsonschema:"家賃(円)"`
	ManagementFeeYen  *int64        `json:"management_fee_yen,omitempty" jsonschema:"管理費・共益費(円)"`
	DepositYen        *int64        `json:"deposit_yen,omitempty" jsonschema:"敷金(円)"`
	KeyMoneyYen       *int64        `json:"key_money_yen,omitempty" jsonschema:"礼金(円)"`
	BuiltYear         *int          `json:"built_year,omitempty" jsonschema:"築年 (西暦)"`
	AreaSquareMeters  *float64      `json:"area_square_meters,omitempty" jsonschema:"専有面積(㎡)"`
	Access            []AccessInput `json:"access,omitempty" jsonschema:"最寄り駅"`
	Amenities         []string      `json:"amenities,omitempty" jsonschema:"設備"`
	Checks            []CheckInput  `json:"checks,omitempty" jsonschema:"検索条件ごとの判定と根拠 (必須)。すべて matched かつ evidence が必要"`
}

// Normalize は入力を検証し、URL と文字列を整える。エラーの文言は呼び出し側にそのまま返してよい
func (o *OfferInput) Normalize() error {
	u, err := NormalizeSourceURL(o.SourceURL)
	if err != nil {
		return err
	}
	o.SourceURL = u

	for _, p := range []**string{&o.Name, &o.Address, &o.RoomLayout, &o.Floor, &o.Direction, &o.RealEstateCompany, &o.AvailableFrom} {
		if *p == nil {
			continue
		}
		v := strings.TrimSpace(**p)
		if !validText(v, maxTextRunes) {
			return errors.New("文字列が長すぎるか不正")
		}
		if v == "" {
			*p = nil
		} else {
			*p = &v
		}
	}
	// 画像の URL はクエリで画像を指すので、そのまま持つ
	for _, p := range []**string{&o.ExteriorImageURL, &o.FloorPlanImageURL} {
		if *p == nil {
			continue
		}
		v := strings.TrimSpace(**p)
		if v == "" {
			*p = nil
			continue
		}
		u, err := url.Parse(v)
		if err != nil || len(v) > maxURLBytes || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsRune(v, 0) {
			return errors.New("画像の URL は https")
		}
		*p = &v
	}
	for _, v := range []*int64{o.RentYen, o.ManagementFeeYen, o.DepositYen, o.KeyMoneyYen} {
		if v != nil && (*v < 0 || *v > maxYen) {
			return errors.New("金額が範囲外")
		}
	}
	if o.BuiltYear != nil && (*o.BuiltYear < 1800 || *o.BuiltYear > 2200) {
		return errors.New("built_year が範囲外")
	}
	if a := o.AreaSquareMeters; a != nil && (*a <= 0 || *a > maxArea) {
		return errors.New("area_square_meters が範囲外")
	}
	if len(o.Access) > maxAccess || len(o.Amenities) > maxAmenities || len(o.Checks) > maxChecks {
		return errors.New("access, amenities, checks のいずれかが多すぎる")
	}
	for i := range o.Access {
		a := &o.Access[i]
		a.Line, a.Station = strings.TrimSpace(a.Line), strings.TrimSpace(a.Station)
		if !validText(a.Line, maxTextRunes) || !validText(a.Station, maxTextRunes) {
			return errors.New("access の文字列が不正")
		}
		if w := a.WalkMinutes; w != nil && (*w < 0 || *w > 1000) {
			return errors.New("walk_minutes が範囲外")
		}
	}
	for _, a := range o.Amenities {
		if !validText(a, maxTextRunes) {
			return errors.New("amenities の文字列が不正")
		}
	}
	if len(o.Checks) == 0 {
		return errors.New("checks が無い")
	}
	for i := range o.Checks {
		c := &o.Checks[i]
		c.Condition, c.Evidence = strings.TrimSpace(c.Condition), strings.TrimSpace(c.Evidence)
		if c.Condition == "" || !validText(c.Condition, maxTextRunes) {
			return errors.New("condition が空か不正")
		}
		if !c.Matched {
			return errors.New("条件を満たさない check がある")
		}
		if c.Evidence == "" || !validText(c.Evidence, maxProofRunes) {
			return errors.New("evidence が空か不正")
		}
	}
	return nil
}

// validText は PostgreSQL に入れられる文字列で、上限内か
func validText(s string, max int) bool {
	return !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= max
}

// NormalizeSourceURL は https の URL だけを受け付け、クエリとフラグメントを落とす。
// 同じ募集かどうかはこの結果で判定する (sql/migrations の正規化と同じ形)
func NormalizeSourceURL(raw string) (string, error) {
	invalid := errors.New("source_url は https の URL")
	raw = strings.TrimSpace(raw)
	if len(raw) > maxURLBytes || strings.ContainsRune(raw, 0) {
		return "", invalid
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Opaque != "" {
		return "", invalid
	}
	u.Host = strings.ToLower(u.Host)
	u.Host = strings.TrimSuffix(u.Host, ":443")
	u.RawQuery, u.ForceQuery, u.Fragment, u.RawFragment = "", false, "", ""
	return u.String(), nil
}

// SourceOf は URL のホストから掲載元の名前を決める
func SourceOf(sourceURL string) string {
	u, err := url.Parse(sourceURL)
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	is := func(domain string) bool { return host == domain || strings.HasSuffix(host, "."+domain) }
	switch {
	case is("homes.co.jp"):
		return "homes"
	case is("realestate.yahoo.co.jp"):
		return "yahoo"
	default:
		return host
	}
}

// PutMarkRequest は PUT /api/offers/{id}/mark
type PutMarkRequest struct {
	Mark string `json:"mark"`
}

func (r *PutMarkRequest) ValidateAndParse() error {
	switch r.Mark {
	case MarkNone, MarkInterested, MarkRejected:
		return nil
	}
	return xerror.InvalidInputErr(errors.New("unknown mark"))
}
