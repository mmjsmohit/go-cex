package controllers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mmjsmohit/go-cex-backend/database"
	"github.com/mmjsmohit/go-cex-backend/models"
)

func CreateAsset(c *gin.Context) {
	var asset models.Asset

	// Step 1: Bind the incoming JSON to the 'user' struct
	if err := c.ShouldBindJSON(&asset); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Step 2: Use GORM to save the user to the database
	err := database.Client.Create(&asset).Error

	// Step 3: Return the created user as JSON
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Asset has been created successfully!",
	})
}

func GetAssets(c *gin.Context) {
	var assets []models.Asset

	// TODO: Write the GORM query here to find the market by ID
	// and preload both "BaseAsset" and "QuoteAsset"
	ctx := context.Background()
	err := database.Client.WithContext(ctx).Find(&assets).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, assets)
}

func GetAsset(c *gin.Context) {
	var asset models.Asset

	id := c.Param("id")

	err := database.Client.First(&asset, "id = ?", id).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, asset)

}
