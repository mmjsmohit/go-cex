package engine

import (
	"fmt"
	"time"

	"github.com/mmjsmohit/go-cex-engine/state"
	"github.com/mmjsmohit/go-cex-engine/types"
)

func ProcessLimitBuy(
	incomingOrder *types.Order,
	book *types.AssetOrderBook,
	balances *state.BalanceManager,
) error {
	remainingQty := incomingOrder.Quantity - incomingOrder.Filled
	requiredQuote := incomingOrder.Quantity * incomingOrder.Price

	err := balances.LockBalances(incomingOrder.UserID, incomingOrder.Market.QuoteAssetID, requiredQuote)

	if err != nil {
		return fmt.Errorf("Error occured while placing order: %w", err)
	}

	incomingOrder.Fills = []types.Fill{}

	for remainingQty > 0 && len(book.Asks) > 0 {
		bestAsk := &book.Asks[0]
		// Best price is more than what the incoming order can pay
		if bestAsk.Price > incomingOrder.Price {
			break
		}

		askRemainingQty := bestAsk.Quantity - bestAsk.Filled
		tradeQty := min(remainingQty, askRemainingQty)
		tradePrice := bestAsk.Price

		balances.SettleTrade(
			incomingOrder.UserID,
			bestAsk.UserID,
			incomingOrder.Market.BaseAssetID,
			incomingOrder.Market.QuoteAssetID,
			tradeQty,
			tradePrice,
			incomingOrder.OrderType,
		)

		incomingOrder.Filled += tradeQty
		bestAsk.Filled += tradeQty
		remainingQty -= tradeQty
		book.LastTradedPrice = tradePrice

		fill := types.Fill{
			OrderID:  incomingOrder.OrderID,
			Price:    tradePrice,
			Quantity: tradeQty,
			FilledAt: time.Now(),
		}

		incomingOrder.Fills = append(incomingOrder.Fills, fill)

		if bestAsk.Quantity-bestAsk.Filled == 0 {
			// Remove the bestAsk from the orderbook
			book.Asks = book.Asks[1:]
		}

		// TODO: Push the fills to the Redis Stream so that the snapshot service can store fills in the DB
	}

	// TODO: Push to the outgoing Redis Stream so that the respective backend can pick up the response
	// Check if there are any remaining quantities that need to go to the bids array
	if remainingQty > 0 {
		// Contruct the remaining order and push to the bids array
		remainingOrder := *incomingOrder
		remainingOrder.Quantity = remainingQty
		remainingOrder.Filled = 0
		remainingOrder.Fills = nil

		book.Bids = append(book.Bids, remainingOrder)
	}

	return nil
}

func ProcessLimitSell(
	incomingOrder *types.Order,
	book *types.AssetOrderBook,
	balances *state.BalanceManager,
) error {
	remainingQty := incomingOrder.Quantity - incomingOrder.Filled
	requiredQuote := incomingOrder.Quantity

	err := balances.LockBalances(incomingOrder.UserID, incomingOrder.Market.BaseAssetID, requiredQuote)

	if err != nil {
		return fmt.Errorf("Error occured while placing order: %w", err)
	}

	incomingOrder.Fills = []types.Fill{}

	for remainingQty > 0 && len(book.Bids) > 0 {
		bestBid := &book.Bids[0]
		// Best bid is less than what the incoming order can sell for
		if bestBid.Price < incomingOrder.Price {
			break
		}

		askRemainingQty := bestBid.Quantity - bestBid.Filled
		tradeQty := min(remainingQty, askRemainingQty)
		tradePrice := bestBid.Price

		balances.SettleTrade(
			bestBid.UserID,
			incomingOrder.UserID,
			incomingOrder.Market.QuoteAssetID,
			incomingOrder.Market.BaseAssetID,
			tradeQty,
			tradePrice,
			incomingOrder.OrderType,
		)

		incomingOrder.Filled += tradeQty
		bestBid.Filled += tradeQty
		remainingQty -= tradeQty
		book.LastTradedPrice = tradePrice

		fill := types.Fill{
			OrderID:  incomingOrder.OrderID,
			Price:    tradePrice,
			Quantity: tradeQty,
			FilledAt: time.Now(),
		}

		incomingOrder.Fills = append(incomingOrder.Fills, fill)

		if (bestBid.Quantity - bestBid.Filled) == 0 {
			// Remove the bestAsk from the orderbook
			book.Bids = book.Bids[1:]
		}

		// TODO: Push the fills to the Redis Stream so that the snapshot service can store fills in the DB
	}

	// TODO: Push to the outgoing Redis Stream so that the respective backend can pick up the response
	// Check if there are any remaining quantities that need to go to the asks array
	if remainingQty > 0 {
		// Contruct the remaining order and push to the bids array
		remainingOrder := *incomingOrder
		remainingOrder.Quantity = remainingQty
		remainingOrder.Filled = 0
		remainingOrder.Fills = nil

		book.Bids = append(book.Asks, remainingOrder)
	}

	return nil
}
