package models

type Market struct {
	ID           string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name         string `json:"name"`
	BaseAssetId  string `json:"baseAssetId" gorm:"type:uuid"`
	QuoteAssetId string `json:"quoteAssetId" gorm:"type:uuid"`
	BaseAsset    Asset  `gorm:"foreignKey:BaseAssetId"`
	QuoteAsset   Asset  `gorm:"foreignKey:QuoteAssetId"`
}
