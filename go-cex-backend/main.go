package main

import (
	"log"
	"os"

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
	// Initialize DB Connection

	database.Connect(os.Getenv("DATABASE_URL"))

	// Initialize Router
	r := gin.Default()

	// Define routes with controllers
	r.GET("/health", controllers.HealthCheck)
	r.POST("/signup", controllers.CreateUser)
	r.POST("/signin", controllers.SignIn)
	r.GET("/me", middleware.AuthMiddleware(), controllers.GetMe)

	r.Run(":3000")
}
