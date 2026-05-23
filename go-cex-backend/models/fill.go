package models

import "time"

type Fill struct {
	ID              string       `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Amount          float64      `json:"amount"`
	Price           float64      `json:"price"`
	OriginalOrderID string       `json:"originalOrderId" gorm:"type:uuid"`
	MakerUserID     string       `json:"makerUserId" gorm:"type:uuid"`
	TakerUserID     string       `json:"takerUserId" gorm:"type:uuid"`
	MarketID        string       `json:"marketId" gorm:"type:uuid"`
	Fee             string       `json:"fee"`
	Type            string       `json:"type"`
	MarketType      string       `json:"marketType"`
	Side            string       `json:"side"`
	LiquidType      string       `json:"liquidType"`
	CreatedAt       time.Time    `gorm:"primaryKey"`
	MakerUser       User         `gorm:"foreignKey:MakerUserID"`
	TakerUser       User         `gorm:"foreignKey:TakerUserID"`
	Market          Market       `gorm:"foreignKey:MarketID"`
	OriginalOrder   OrderHistory `gorm:"foreignKey:OriginalOrderID"`
}
