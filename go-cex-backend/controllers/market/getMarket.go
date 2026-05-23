package controllers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mmjsmohit/go-cex-backend/database"
	"github.com/mmjsmohit/go-cex-backend/models"
)

func GetMarket(c *gin.Context) {
	marketID := c.Param("id") // Gets the ID from the URL (e.g., /markets/:id)
	var market models.Market

	// TODO: Write the GORM query here to find the market by ID
	// and preload both "BaseAsset" and "QuoteAsset"
	ctx := context.Background()
	err := database.Client.WithContext(ctx).Preload("BaseAsset").Preload("QuoteAsset").Where("id = ?", marketID).First(&market).Error

	// if err != nil { ... handle error ... }
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, market)
}
