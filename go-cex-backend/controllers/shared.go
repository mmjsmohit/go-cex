package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/mmjsmohit/go-cex-backend/database"
	"github.com/redis/go-redis/v9"
)

var ChannelMap sync.Map

func decodeResponseData(responseData string) (any, error) {
	var data any
	if err := json.Unmarshal([]byte(responseData), &data); err != nil {
		return nil, err
	}

	return data, nil
}

func ListenForResponses() {
	ctx := context.Background()

	streamName := "response:backend-node-1"

	fmt.Println("Backend listener started on stream:", streamName)

	lastID := "0"

	for {
		streams, err := database.RedisClient.XRead(ctx, &redis.XReadArgs{
			Streams: []string{streamName, lastID},
			Count:   1,
			Block:   0,
		}).Result()

		if err == redis.Nil {
			continue
		}

		for _, stream := range streams {
			for _, message := range stream.Messages {
				lastID = message.ID

				responseData, ok := message.Values["responseData"].(string)
				if !ok {
					continue
				}

				// 3. Extract the orderId (correlationId) from the JSON
				var result map[string]any
				if err := json.Unmarshal([]byte(responseData), &result); err != nil {
					log.Printf("Failed to unmarshal response: %v", err)
					continue
				}

				correlationId := ""
				if id, ok := result["orderId"].(string); ok {
					correlationId = id
				} else if id, ok := result["balanceId"].(string); ok {
					correlationId = id
				}
				if correlationId == "" {
					log.Printf("Response missing correlation id")
					continue
				}

				if chIface, exists := ChannelMap.Load(correlationId); exists {
					if ch, ok := chIface.(chan string); ok {
						ch <- responseData
					}
				}

				database.RedisClient.XDel(ctx, streamName, message.ID)
			}
		}
	}
}
