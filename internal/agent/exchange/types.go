package exchange

import (
	"context"

	"quantsaas/internal/protocol/agentws"
)

type OrderResult struct {
	ClientOrderID string
	Status        string
	Symbol        string
	Action        string
	FilledQty     float64
	FilledPrice   float64
	Fee           float64
	Message       string
}

type Adapter interface {
	Balances(ctx context.Context) ([]agentws.BalanceSnapshot, error)
	Execute(ctx context.Context, command agentws.TradeCommand) (OrderResult, []agentws.BalanceSnapshot, error)
	Configured() bool
}
