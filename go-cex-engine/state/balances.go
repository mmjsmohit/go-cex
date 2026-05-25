package state

import (
	"fmt"
	"sync"

	"github.com/mmjsmohit/go-cex-engine/types"
)

type AssetBalance struct {
	AssetId      string
	Amount       float64
	LockedAmount float64
}

type BalanceManager struct {
	mu       sync.RWMutex
	balances map[string]map[string]*AssetBalance
}

func NewBalanceManager() *BalanceManager {
	emptyBalances := make(map[string]map[string]*AssetBalance)

	return &BalanceManager{
		balances: emptyBalances,
	}
}

func (bm *BalanceManager) GetOrCreateAssetBalance(marketId string) map[string]*AssetBalance {
	value, ok := bm.balances[marketId]
	if !ok {
		// Specified market does not yet exist in the orderbook, so create one
		value = make(map[string]*AssetBalance)
		bm.balances[marketId] = value
		return value
	} else {
		return bm.balances[marketId]
	}
}

func (bm *BalanceManager) ensureAssetExists(userId string, assetId string) *AssetBalance {
	userBals, ok := bm.balances[userId]
	if !ok {
		userBals = make(map[string]*AssetBalance)
		bm.balances[userId] = userBals
	}

	assetBal, ok := userBals[assetId]
	if !ok {
		assetBal = &AssetBalance{
			AssetId:      assetId,
			Amount:       0,
			LockedAmount: 0,
		}
		userBals[assetId] = assetBal
	}

	return assetBal
}

func (bm *BalanceManager) AddBalance(update *types.BalanceUpdate) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	assetBal := bm.ensureAssetExists(update.UserId, update.AssetId)
	assetBal.Amount += update.AssetAmount

	return nil
}

func (bm *BalanceManager) GetBalance(userId string) (map[string]*AssetBalance, error) {
	bm.mu.RLock()
	defer bm.mu.RUnlock()

	userBal := bm.balances[userId]
	if userBal == nil {
		return nil, fmt.Errorf("User does not exist in the balance record")
	}

	return userBal, nil
}

func (bm *BalanceManager) LockBalances(userId string, assetId string, amountToLock float64) error {
	bm.mu.Lock()
	defer bm.mu.Unlock()

	// Check if the userId exists in the balances map
	userBalances, ok := bm.balances[userId]
	if !ok {
		return fmt.Errorf("User does not exist in the balance record")
	}

	fmt.Printf("Trying to lock the asset with id: %s from the user %s", assetId, userId)
	// Check if the user has mentioned assets in the balances map
	userAssetBalance, ok := userBalances[assetId]

	// Iterate over the outer map
	for outerKey, innerMap := range bm.balances {
		fmt.Printf("Owner: %s\n", outerKey)

		// Iterate over the inner map
		for innerKey, assetPtr := range innerMap {
			if assetPtr != nil {
				// Use %+v or %#v to print struct fields with values
				fmt.Printf("  - Wallet: %s | Asset: %+v\n", innerKey, assetPtr)
			} else {
				fmt.Printf("  - Wallet: %s | Asset: <nil>\n", innerKey)
			}
		}
	}

	if !ok {
		return fmt.Errorf("User does not have a record of given asset in Balances")
	}

	if userAssetBalance.Amount < amountToLock {
		return fmt.Errorf("Insufficient funds available, cannot lock balance")
	}

	userAssetBalance.Amount -= amountToLock
	userAssetBalance.LockedAmount += amountToLock

	return nil
}

func (bm *BalanceManager) SettleTrade(
	buyerId string, sellerId string, baseAssetId string, quoteAssetId string, qty float64, price float64, orderType types.OrderType,
) {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	buyerBase := bm.ensureAssetExists(buyerId, baseAssetId)
	buyerQuote := bm.ensureAssetExists(buyerId, quoteAssetId)
	sellerBase := bm.ensureAssetExists(sellerId, baseAssetId)
	sellerQuote := bm.ensureAssetExists(sellerId, quoteAssetId)

	tradeValue := qty * price

	buyerBase.Amount += qty
	sellerQuote.Amount += tradeValue

	buyerQuote.LockedAmount -= tradeValue
	sellerBase.LockedAmount -= qty
}
