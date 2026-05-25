package database

import (
	"log"
	"os"

	"github.com/mmjsmohit/go-cex-backend/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Client *gorm.DB
var RedisClient *redis.Client

func ConnectRedis() {
	redis_url := os.Getenv("REDIS_URL")
	opt, err := redis.ParseURL(redis_url)

	if err != nil {
		log.Fatalf("There is an error connecting to redis: %v", err)
	}

	RedisClient = redis.NewClient(opt)
}

func Connect() *gorm.DB {
	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{})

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
