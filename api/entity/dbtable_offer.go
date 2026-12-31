package entity

import "time"

// DBOffer は rental_offers の行。jsonb は生のまま受け取る
type DBOffer struct {
	ID                int64
	SearchProfileID   int64
	Source            string
	SourceURL         string
	Name              *string
	Address           *string
	RentYen           *int64
	ManagementFeeYen  *int64
	DepositYen        *int64
	KeyMoneyYen       *int64
	RoomLayout        *string
	AreaSquareMeters  *float64
	BuiltYear         *int
	Floor             *string
	Direction         *string
	Access            []byte
	Amenities         []byte
	RealEstateCompany *string
	ExteriorImageURL  *string
	FloorPlanImageURL *string
	Details           []byte
	LastCheckedAt     time.Time
	FirstSeenAt       time.Time
	Status            string
	Mark              string
}
