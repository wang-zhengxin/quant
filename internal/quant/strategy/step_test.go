package strategy

import (
	"reflect"
	"testing"
)

func TestStepIsDeterministic(t *testing.T) {
	input := risingInput()
	first := Step(input)
	second := Step(input)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("Step returned different outputs: %+v != %+v", first, second)
	}
}

func TestStepSkipsWhenMarketDataInsufficient(t *testing.T) {
	output := Step(StrategyInput{
		Closes:     []float64{100, 101},
		Timestamps: []int64{1, 2},
		Portfolio:  PortfolioSnapshot{Cash: 1000},
		Params:     Params{ShortWindow: 2, LongWindow: 5},
	})
	if len(output.Intents) != 0 {
		t.Fatalf("expected no intents, got %+v", output.Intents)
	}
	if output.Reason != "insufficient_market_data" {
		t.Fatalf("unexpected reason: %s", output.Reason)
	}
}

func TestStepCreatesBuyIntentForRisingMarket(t *testing.T) {
	output := Step(risingInput())
	if len(output.Intents) != 1 {
		t.Fatalf("expected one intent, got %+v", output.Intents)
	}
	intent := output.Intents[0]
	if intent.Side != "buy" || intent.Quantity <= 0 || intent.Price <= 0 {
		t.Fatalf("unexpected buy intent: %+v", intent)
	}
	if output.Runtime.StepCount != 1 || output.Runtime.LastProcessedTimestamp != 20 {
		t.Fatalf("runtime was not advanced: %+v", output.Runtime)
	}
}

func TestStepCreatesSellIntentForFallingMarket(t *testing.T) {
	closes := make([]float64, 20)
	timestamps := make([]int64, 20)
	for i := range closes {
		closes[i] = 120 - float64(i)
		timestamps[i] = int64(i + 1)
	}
	output := Step(StrategyInput{
		Closes:     closes,
		Timestamps: timestamps,
		Portfolio:  PortfolioSnapshot{Cash: 100, ActivePosition: 4},
		Params:     Params{ShortWindow: 3, LongWindow: 10, MinActivePosition: 0.05, MaxActivePosition: 0.8, RebalanceThreshold: 0.01, OrderFraction: 0.5},
	})
	if len(output.Intents) != 1 {
		t.Fatalf("expected one intent, got %+v", output.Intents)
	}
	intent := output.Intents[0]
	if intent.Side != "sell" || intent.Quantity <= 0 || intent.Price <= 0 {
		t.Fatalf("unexpected sell intent: %+v", intent)
	}
}

func risingInput() StrategyInput {
	closes := make([]float64, 20)
	timestamps := make([]int64, 20)
	for i := range closes {
		closes[i] = 100 + float64(i)
		timestamps[i] = int64(i + 1)
	}
	return StrategyInput{
		Closes:     closes,
		Timestamps: timestamps,
		Portfolio:  PortfolioSnapshot{Cash: 1000},
		Params:     Params{ShortWindow: 3, LongWindow: 10, MinActivePosition: 0.05, MaxActivePosition: 0.8, RebalanceThreshold: 0.01, OrderFraction: 0.5},
	}
}
