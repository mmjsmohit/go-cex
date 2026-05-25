package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mmjsmohit/go-cex-backend/database"
	"github.com/redis/go-redis/v9"
)

func GetBalance(c *gin.Context) {
	correlationId := uuid.New().String()
	ch := make(chan string)

	ChannelMap.Store(correlationId, ch)
	defer ChannelMap.Delete(correlationId)

	var getBalance struct {
		BalanceId string `json:"balanceId"`
		UserId    string `json:"userId"`
	}

	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "You are not authorized to access this resource",
		})
		return
	}

	getBalance.UserId = userId.(string)
	getBalance.BalanceId = correlationId

	getBalanceJson, orderJsonErr := json.Marshal(getBalance)
	if orderJsonErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": orderJsonErr.Error(),
		})
		return
	}

	getBalanceString := string(getBalanceJson)

	ctx := context.Background()

	err := database.RedisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: "stream:incoming:balance",
		Values: map[string]any{
			"balanceData": getBalanceString,
			"messageType": "get_balance",
			"replyTo":     "response:backend-node-1", // The stream our listener will watch
		},
	}).Err()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send get balance request to engine"})
		return
	}

	select {
	case responseData := <-ch:
		data, err := decodeResponseData(responseData)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse response"})
			return
		}

		if responseMap, ok := data.(map[string]any); ok {
			if balances, exists := responseMap["balances"]; exists {
				data = balances
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Fetched balance successfully",
			"data":    data,
		})
	case <-time.After(5 * time.Second):
		c.JSON(http.StatusGatewayTimeout, gin.H{
			"error": "Engine took too long to respond",
		})
	}

}

func AddBalance(c *gin.Context) {
	correlationId := uuid.New().String()
	ch := make(chan string)
	ChannelMap.Store(correlationId, ch)
	defer ChannelMap.Delete(correlationId)

	var addBalance struct {
		BalanceId   string  `json:"balanceId"`
		AssetAmount float64 `json:"assetAmount"`
		AssetID     string  `json:"assetId"`
		UserId      string  `json:"userId"`
	}

	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "You are not authorized to access this resource",
		})
		return
	}

	addBalance.UserId = userId.(string)
	addBalance.BalanceId = correlationId
	if err := c.ShouldBindJSON(&addBalance); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	addBalanceJson, orderJsonErr := json.Marshal(addBalance)
	if orderJsonErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": orderJsonErr.Error(),
		})
		return
	}

	addBalanceString := string(addBalanceJson)

	ctx := context.Background()

	err := database.RedisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: "stream:incoming:balance",
		Values: map[string]any{
			"balanceData": addBalanceString,
			"messageType": "add_balance",
			"replyTo":     "response:backend-node-1", // The stream our listener will watch
		},
	}).Err()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send order to engine"})
		return
	}

	select {
	case responseData := <-ch:
		data, err := decodeResponseData(responseData)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse response"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Balance added successfully",
			"data":    data,
		})
	case <-time.After(5 * time.Second):
		c.JSON(http.StatusGatewayTimeout, gin.H{
			"error": "Engine took too long to respond",
		})
	}
}
