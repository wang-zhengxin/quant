package exchange

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"quantsaas/internal/protocol/agentws"
)

type Simulated struct {
	mu       sync.Mutex
	balances map[string]float64
	price    float64
}

func NewSimulated(initialUSDT, initialBTC, price float64) *Simulated {
	if price <= 0 {
		price = 65000
	}
	return &Simulated{balances: map[string]float64{"USDT": initialUSDT, "BTC": initialBTC}, price: price}
}

func (s *Simulated) Configured() bool {
	return true
}

func (s *Simulated) Balances(ctx context.Context) ([]agentws.BalanceSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshot(), nil
}

func (s *Simulated) Execute(ctx context.Context, command agentws.TradeCommand) (OrderResult, []agentws.BalanceSnapshot, error) {
	if err := agentws.ValidateTradeCommand(command); err != nil {
		return OrderResult{}, nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	base := baseAsset(command.Symbol)
	result := OrderResult{ClientOrderID: command.ClientOrderID, Symbol: command.Symbol, Action: command.Action, FilledPrice: s.price}
	switch command.Action {
	case agentws.ActionBuy:
		if s.balances["USDT"] < command.AmountUSDT {
			result.Status = agentws.ExecutionFailed
			result.Message = "insufficient USDT"
			return result, s.snapshot(), nil
		}
		qty := command.AmountUSDT / s.price
		s.balances["USDT"] -= command.AmountUSDT
		s.balances[base] += qty
		result.Status = agentws.ExecutionFilled
		result.FilledQty = qty
	case agentws.ActionSell:
		if s.balances[base] < command.QtyAsset {
			result.Status = agentws.ExecutionFailed
			result.Message = fmt.Sprintf("insufficient %s", base)
			return result, s.snapshot(), nil
		}
		s.balances[base] -= command.QtyAsset
		s.balances["USDT"] += command.QtyAsset * s.price
		result.Status = agentws.ExecutionFilled
		result.FilledQty = command.QtyAsset
	}
	return result, s.snapshot(), nil
}

func (s *Simulated) snapshot() []agentws.BalanceSnapshot {
	balances := make([]agentws.BalanceSnapshot, 0, len(s.balances))
	for asset, total := range s.balances {
		balances = append(balances, agentws.BalanceSnapshot{Asset: asset, Available: total, Total: total})
	}
	return balances
}

func baseAsset(symbol string) string {
	base, _, ok := strings.Cut(symbol, "/")
	if ok {
		return base
	}
	return symbol
}
