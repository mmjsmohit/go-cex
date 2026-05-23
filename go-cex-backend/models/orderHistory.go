package models

import "time"

type OrderHistory struct {
	ID        string  `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Amount    float64 `json:"amount"`
	Price     float64 `json:"price"`
	Type      string  `json:"type"`
	Side      string  `json:"side"`
	Status    string  `json:"status"`
	UserID    string  `json:"userId" gorm:"type:uuid"`
	MarketID  string  `json:"marketId" gorm:"type:uuid"`
	User      User    `gorm:"foreignKey:UserID"`
	Market    Market  `gorm:"foreignKey:MarketID"`
	CreatedAt time.Time
}
