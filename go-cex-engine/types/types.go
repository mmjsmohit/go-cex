package types

import (
	"fmt"
	"time"
)

type TradeSide string

const (
	TradeSideBuy  TradeSide = "BUY"
	TradeSideSell TradeSide = "SELL"
)

type OrderType string

const (
	OrderTypeLimit  OrderType = "LIMIT"
	OrderTypeMarket OrderType = "MARKET"
)

type OrderCompletion string

const (
	OrderCompletionCompleted OrderCompletion = "COMPLETED"
	OrderCompletionPartial   OrderCompletion = "PARTIAL"
	OrderCompletionCancelled OrderCompletion = "CANCELLED"
)

type OrderBook map[string]AssetOrderBook

type Market struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	BaseAssetID  string `json:"baseAssetId"`
	QuoteAssetID string `json:"quoteAssetId"`
}

func (m Market) String() string {
	return fmt.Sprintf("Market ID %s has the symbol %s with base asset as %s and quote asset as %s", m.ID, m.Name, m.BaseAssetID, m.QuoteAssetID)
}

type Fill struct {
	OrderID  string    `json:"orderId"`
	Price    float64   `json:"price"`
	Quantity float64   `json:"quantity"`
	FilledAt time.Time `json:"filledAt"`
}

type Order struct {
	OrderID   string    `json:"orderId"`
	UserID    string    `json:"userId"`
	Price     float64   `json:"price,omitempty"`
	Quantity  float64   `json:"quantity"`
	Filled    float64   `json:"filled"`
	OrderType OrderType `json:"orderType"`
	TradeSide TradeSide `json:"tradeSide"`
	CreatedAt time.Time `json:"createdAt"`
	Market    Market    `json:"market"`
	Fills     []Fill    `json:"fills"`
}

type BalanceUpdate struct {
	BalanceId   string  `json:"balanceId"`
	UserId      string  `json:"userId"`
	AssetId     string  `json:"assetId"`
	AssetAmount float64 `json:"assetAmount"`
}

type AssetOrderBook struct {
	Bids            []Order `json:"bids"`
	Asks            []Order `json:"asks"`
	LastTradedPrice float64 `json:"lastTradedPrice"`
}
