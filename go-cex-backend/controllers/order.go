package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mmjsmohit/go-cex-backend/database"
	"github.com/redis/go-redis/v9"
)

func CreateOrder(c *gin.Context) {
	correlationId := uuid.New().String()
	ch := make(chan string)
	ChannelMap.Store(correlationId, ch)

	defer ChannelMap.Delete(correlationId)

	userId, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "You are not authorized to access this resource",
		})
		return
	}

	var newOrder struct {
		Price        float64 `json:"price"`
		Quantity     float64 `json:"quantity"`
		Margin       float64 `json:"margin"`
		Leverage     float64 `json:"leverage"`
		MarketSymbol string  `json:"marketSymbol"`
		TradeSide    string  `json:"tradeSide"`
		OrderType    string  `json:"orderType"`
		MarketType   string  `json:"marketType"`
		UserId       string  `json:"userId"`
	}

	newOrder.UserId = userId.(string)

	if err := c.ShouldBindJSON(&newOrder); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	orderJson, orderJsonErr := json.Marshal(newOrder)
	if orderJsonErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": orderJsonErr.Error(),
		})
		return
	}

	orderJsonString := string(orderJson)

	ctx := context.Background()

	err := database.RedisClient.XAdd(ctx, &redis.XAddArgs{
		Stream: fmt.Sprintf("stream:incoming:%s", newOrder.MarketSymbol),
		Values: map[string]any{
			"orderData":   orderJsonString,
			"messageType": "create_order",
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
			"message": "Order processed successfully",
			"data":    data,
		})
	case <-time.After(5 * time.Second):
		c.JSON(http.StatusGatewayTimeout, gin.H{
			"error": "Engine took too long to respond",
		})
	}
}
