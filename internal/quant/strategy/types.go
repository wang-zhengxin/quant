package strategy

type Params struct {
	ShortWindow        int     `json:"shortWindow"`
	LongWindow         int     `json:"longWindow"`
	MinActivePosition  float64 `json:"minActivePosition"`
	MaxActivePosition  float64 `json:"maxActivePosition"`
	RebalanceThreshold float64 `json:"rebalanceThreshold"`
	OrderFraction      float64 `json:"orderFraction"`
}

type PortfolioSnapshot struct {
	Cash           float64 `json:"cash"`
	ActivePosition float64 `json:"activePosition"`
	SealedPosition float64 `json:"sealedPosition"`
}

type RuntimeState struct {
	LastProcessedTimestamp int64   `json:"lastProcessedTimestamp"`
	LastPrice              float64 `json:"lastPrice"`
	TargetActivePosition   float64 `json:"targetActivePosition"`
	StepCount              int     `json:"stepCount"`
}

type StrategyInput struct {
	Closes     []float64         `json:"closes"`
	Timestamps []int64           `json:"timestamps"`
	Portfolio  PortfolioSnapshot `json:"portfolio"`
	Runtime    RuntimeState      `json:"runtime"`
	Params     Params            `json:"params"`
}

type Intent struct {
	Side     string  `json:"side"`
	Symbol   string  `json:"symbol"`
	Quantity float64 `json:"quantity"`
	Price    float64 `json:"price"`
	Reason   string  `json:"reason"`
}

type StrategyOutput struct {
	Runtime              RuntimeState `json:"runtime"`
	TargetActivePosition float64      `json:"targetActivePosition"`
	Intents              []Intent     `json:"intents"`
	Equity               float64      `json:"equity"`
	Reason               string       `json:"reason"`
}

func DefaultParams() Params {
	return Params{
		ShortWindow:        5,
		LongWindow:         20,
		MinActivePosition:  0.05,
		MaxActivePosition:  0.7,
		RebalanceThreshold: 0.03,
		OrderFraction:      0.25,
	}
}
