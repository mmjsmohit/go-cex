package database

import (
	"log"

	"github.com/mmjsmohit/go-cex-backend/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Client *gorm.DB

func Connect(url string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{})

	if err != nil {
		log.Fatalf("There is an error connecting to the database: %v", err)
	}

	Client = db

	db.AutoMigrate(
		&models.User{},
		&models.Asset{},
		&models.Fill{},
		&models.OrderHistory{},
		&models.Market{},
	)

	return Client
}
