package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/mmjsmohit/go-cex-backend/controllers"
	"github.com/mmjsmohit/go-cex-backend/database"
	"github.com/mmjsmohit/go-cex-backend/middleware"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	// Initialize DB & Redis Connections
	database.Connect()
	database.ConnectRedis()

	go controllers.ListenForResponses()

	// Initialize Router
	r := gin.Default()

	// Define routes with controllers
	r.GET("/health", controllers.HealthCheck)

	// User Routes
	r.POST("/signup", controllers.CreateUser)
	r.POST("/signin", controllers.SignIn)
	r.GET("/me", middleware.AuthMiddleware(), controllers.GetMe)

	// Balance Routes
	r.GET("/balance", middleware.AuthMiddleware(), controllers.GetBalance)      // Fetches the balance of a particular user
	r.POST("/balance/add", middleware.AuthMiddleware(), controllers.AddBalance) // For adding balance for a user

	// Order Routes
	r.POST("/order", middleware.AuthMiddleware(), controllers.CreateOrder)

	// Market Routes
	r.GET("/markets", controllers.GetMarkets)
	r.GET("/market/:id", controllers.GetMarket)
	r.POST("/market", middleware.AuthMiddleware(), controllers.CreateMarket)

	// Asset Routes
	r.POST("/asset", middleware.AuthMiddleware(), controllers.CreateAsset)
	r.GET("/assets", middleware.AuthMiddleware(), controllers.GetAssets)
	r.GET("/asset/:id", middleware.AuthMiddleware(), controllers.GetAsset)

	r.Run(":3000")
}
