package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/mmjsmohit/go-cex-engine/state"
	"github.com/mmjsmohit/go-cex-engine/types"
	"github.com/redis/go-redis/v9"
)

type MarketWorker struct {
	MarketID string
	Book     types.AssetOrderBook
	Balances *state.BalanceManager
	Redis    *redis.Client
}

func NewMarketWorker(marketId string, balances *state.BalanceManager, rdb *redis.Client) *MarketWorker {
	// Initialize an empty market with 0 buds and 0 asks
	return &MarketWorker{
		MarketID: marketId,
		Book: types.AssetOrderBook{
			Bids:            []types.Order{},
			Asks:            []types.Order{},
			LastTradedPrice: 0,
		},
		Balances: balances,
		Redis:    rdb,
	}
}

func (w *MarketWorker) Start(ctx context.Context) {
	streamName := fmt.Sprintf("stream:incoming_orders:%s", w.MarketID)
	groupName := "engine_group"
	consumerName := fmt.Sprintf("consumer_%s", w.MarketID)

	_ = w.Redis.XGroupCreateMkStream(ctx, streamName, groupName, "0").Err()

	fmt.Printf("Started matching engine for %s\n", w.MarketID)

	for {
		select {
		case <-ctx.Done():
			// This block runs if the main thread tells the worker to shut down
			fmt.Printf("Shutting down worker for %s\n", w.MarketID)
			return
		default:
			streams, err := w.Redis.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    groupName,
				Consumer: consumerName,
				Streams:  []string{streamName, ">"},
				Count:    10,
				Block:    0,
			}).Result()

			if err != nil {
				log.Printf("Redis error on market %s: %v", w.MarketID, err)
				continue
			}

			for _, stream := range streams {
				for _, message := range stream.Messages {

					orderJson, ok := message.Values["orderData"].(string)
					if !ok {
						log.Printf("Invalid message format: %v", message.Values)
						continue
					}

					order := types.Order{}
					json.Unmarshal([]byte(orderJson), &order)

					fmt.Println(order)

					if order.TradeSide == types.TradeSideBuy && order.OrderType == types.OrderTypeLimit {
						err = ProcessLimitBuy(&order, &w.Book, w.Balances)
					} else {
						err = ProcessLimitSell(&order, &w.Book, w.Balances)
					}

					w.Redis.XAck(ctx, streamName, groupName, message.ID)
				}
			}
		}
	}
}
