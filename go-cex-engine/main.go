package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/mmjsmohit/go-cex-engine/engine"
	"github.com/mmjsmohit/go-cex-engine/state"
	"github.com/mmjsmohit/go-cex-engine/types"
	"github.com/redis/go-redis/v9"
)

// fetchMarkets hits the backend API to get the list of active markets
func fetchMarkets() ([]types.Market, error) {
	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendURL = "http://localhost:3000"
	}

	endpoint := fmt.Sprintf("%s/markets", backendURL)

	resp, err := http.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch markets: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("backend returned non-200 status: %d", resp.StatusCode)
	}

	var markets []types.Market

	if err := json.NewDecoder(resp.Body).Decode(&markets); err != nil {
		return nil, fmt.Errorf("failed to decode markets JSON: %w", err)
	}

	fmt.Println("Fetched markets from backend")
	for i, v := range markets {
		fmt.Printf("Market %d: ID: %s\n Symbol: %s\n Base Asset: %s\n Quote Asset: %s\n\n", i+1, v.ID, v.Name, v.BaseAssetID, v.QuoteAssetID)
	}
	return markets, nil
}

func main() {
	fmt.Println("Booting up Matching Engine...")
	ctx := context.Background()

	markets, err := fetchMarkets()

	if err != nil {
		log.Fatalf("Fatal error on startup: %v", err)
	}

	if len(markets) == 0 {
		log.Fatalf("No markets found, shutting down")
	}

	fmt.Println("Fetched markets successfully from the backend")

	opt, err := redis.ParseURL("rediss://default:gQAAAAAAAUcfAAIgcDEwNDkzMmY3MjIwNWM0ZmVkOWE4NWZlYTYzZTMyNThhOA@enormous-tick-83743.upstash.io:6379")
	subscriberClient := redis.NewClient(opt)

	balances := state.NewBalanceManager()

	for _, market := range markets {
		worker := engine.NewMarketWorker(market.ID, market.Name, balances, subscriberClient)
		go worker.Start(ctx)
	}

	balanceWorker := engine.NewBalanceWorker("", "", balances, subscriberClient)
	go balanceWorker.Start(ctx)

	select {}

}
