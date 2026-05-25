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
	Symbol   string
	Book     types.AssetOrderBook
	Balances *state.BalanceManager
	Redis    *redis.Client
}

func NewMarketWorker(marketId string, marketSymbol string, balances *state.BalanceManager, rdb *redis.Client) *MarketWorker {
	// Initialize an empty market with 0 buds and 0 asks
	return &MarketWorker{
		MarketID: marketId,
		Symbol:   marketSymbol,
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
	streamName := fmt.Sprintf("stream:incoming:%s", w.Symbol)
	groupName := "engine_group"
	consumerName := fmt.Sprintf("consumer_%s", w.Symbol)

	_ = w.Redis.XGroupCreateMkStream(ctx, streamName, groupName, "0").Err()

	fmt.Printf("Started matching engine for %s\n", w.Symbol)

	for {
		select {
		case <-ctx.Done():
			// This block runs if the main thread tells the worker to shut down
			fmt.Printf("Shutting down worker for %s\n", w.Symbol)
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
				log.Printf("Redis error on market %s: %v", w.Symbol, err)
				continue
			}

			for _, stream := range streams {
				for _, message := range stream.Messages {

					orderJson, ok := message.Values["orderData"].(string)
					replyTo, ok := message.Values["replyTo"].(string)
					messageType, ok := message.Values["messageType"].(string)

					if !ok {
						log.Printf("Invalid message format: %v", message.Values)
						continue
					}

					order := types.Order{}
					json.Unmarshal([]byte(orderJson), &order)

					fmt.Println(order)
					switch messageType {
					case "create_order":
						if order.TradeSide == types.TradeSideBuy && order.OrderType == types.OrderTypeLimit {
							err = ProcessLimitBuy(&order, &w.Book, w.Balances)
						} else {
							err = ProcessLimitSell(&order, &w.Book, w.Balances)
						}
					}

					if err != nil {
						log.Printf("Error processing order: %v", err)
					}

					responseJson, err := json.Marshal(order)

					if err != nil {
						log.Printf("Failed to marshal response: %v", err)
					} else {
						err = w.Redis.XAdd(ctx, &redis.XAddArgs{
							Stream: replyTo,
							Values: map[string]any{
								"responseData": string(responseJson),
							},
						}).Err()

						if err != nil {
							log.Printf("Failed to send response to %s: %v", replyTo, err)
						}
					}

					w.Redis.XAck(ctx, streamName, groupName, message.ID)
				}
			}
		}
	}
}

// Responsible for processing balance related updates (depositing/withdrawl) from the backend
type BalanceWorker struct {
	Balances *state.BalanceManager
	Redis    *redis.Client
}

func NewBalanceWorker(marketId string, marketSymbol string, balances *state.BalanceManager, rdb *redis.Client) *BalanceWorker {
	return &BalanceWorker{
		Balances: balances,
		Redis:    rdb,
	}
}

func (bw *BalanceWorker) Start(ctx context.Context) {
	streamName := "stream:incoming:balance"
	groupName := "engine_group"
	consumerName := "consumer_balance"

	_ = bw.Redis.XGroupCreateMkStream(ctx, streamName, groupName, "0").Err()

	fmt.Printf("Started balance worker")

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Shutting down balance worker\n")
			return
		default:
			streams, err := bw.Redis.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    groupName,
				Consumer: consumerName,
				Streams:  []string{streamName, ">"},
				Count:    10,
				Block:    0,
			}).Result()

			if err != nil {
				log.Printf("Redis error on balance: %v", err)
				continue
			}

			for _, stream := range streams {
				for _, message := range stream.Messages {

					balanceJson, balanceOK := message.Values["balanceData"].(string)
					messageType, messageTypeOK := message.Values["messageType"].(string)
					replyTo, replyToOK := message.Values["replyTo"].(string)

					if !balanceOK || !messageTypeOK || !replyToOK {
						log.Printf("Invalid message format: %v", message.Values)
						continue
					}

					balance := types.BalanceUpdate{}
					if err := json.Unmarshal([]byte(balanceJson), &balance); err != nil {
						log.Printf("Failed to parse balance payload: %v", err)
						bw.Redis.XAck(ctx, streamName, groupName, message.ID)
						continue
					}

					fmt.Println(balance)

					var responsePayload any

					switch messageType {
					case "add_balance":
						err = bw.Balances.AddBalance(&balance)
						if err == nil {
							responsePayload = balance
						}
					case "get_balance":
						balances, getErr := bw.Balances.GetBalance(balance.UserId)
						if getErr != nil {
							log.Printf("Error getting balance: %v", getErr)
						} else {
							responsePayload = map[string]any{
								"balanceId": balance.BalanceId,
								"balances":  balances,
							}
						}
					default:
						log.Printf("Unknown balance message type: %s", messageType)
					}

					if err != nil {
						log.Printf("Error processing balance update: %v", err)
					}

					if responsePayload != nil {
						responseJson, err := json.Marshal(responsePayload)
						if err != nil {
							log.Printf("Failed to marshal response: %v", err)
						} else {
							err = bw.Redis.XAdd(ctx, &redis.XAddArgs{
								Stream: replyTo,
								Values: map[string]any{
									"responseData": string(responseJson),
								},
							}).Err()

							if err != nil {
								log.Printf("Failed to send response to %s: %v", replyTo, err)
							}
						}
					}

					bw.Redis.XAck(ctx, streamName, groupName, message.ID)
				}
			}
		}
	}
}
