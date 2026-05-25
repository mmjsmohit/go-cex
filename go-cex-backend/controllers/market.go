package controllers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mmjsmohit/go-cex-backend/database"
	"github.com/mmjsmohit/go-cex-backend/models"
)

func GetMarkets(c *gin.Context) {
	var markets []models.Market

	ctx := context.Background()
	err := database.Client.WithContext(ctx).Preload("BaseAsset").Preload("QuoteAsset").Find(&markets).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, markets)
}

func GetMarket(c *gin.Context) {
	var market models.Market

	id := c.Param("id")

	ctx := context.Background()
	err := database.Client.WithContext(ctx).First(&market, "id = ?", id).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, market)
}

func CreateMarket(c *gin.Context) {
	var market models.Market

	// Step 1: Bind the incoming JSON to the 'user' struct
	if err := c.ShouldBindJSON(&market); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Step 2: Use GORM to save the user to the database
	err := database.Client.Create(&market).Error

	// Step 3: Return the created user as JSON
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Market has been created successfully!",
	})
}
