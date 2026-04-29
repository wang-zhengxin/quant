package strategy

func Step(input StrategyInput) StrategyOutput {
	params := normalizeParams(input.Params)
	portfolio := input.Portfolio
	runtime := input.Runtime
	equity := portfolio.Cash
	if len(input.Closes) > 0 {
		equity += (portfolio.ActivePosition + portfolio.SealedPosition) * input.Closes[len(input.Closes)-1]
	}

	if len(input.Closes) < params.LongWindow || len(input.Timestamps) == 0 {
		return StrategyOutput{
			Runtime:              runtime,
			TargetActivePosition: runtime.TargetActivePosition,
			Equity:               equity,
			Reason:               "insufficient_market_data",
		}
	}

	latestPrice := input.Closes[len(input.Closes)-1]
	shortAvg := average(input.Closes[len(input.Closes)-params.ShortWindow:])
	longAvg := average(input.Closes[len(input.Closes)-params.LongWindow:])
	trend := 0.0
	if longAvg > 0 {
		trend = (shortAvg - longAvg) / longAvg
	}
	target := clamp(params.MinActivePosition+trend*6, params.MinActivePosition, params.MaxActivePosition)
	activeValue := portfolio.ActivePosition * latestPrice
	current := 0.0
	if equity > 0 {
		current = activeValue / equity
	}
	delta := target - current

	runtime.LastProcessedTimestamp = input.Timestamps[len(input.Timestamps)-1]
	runtime.LastPrice = latestPrice
	runtime.TargetActivePosition = target
	runtime.StepCount++

	output := StrategyOutput{
		Runtime:              runtime,
		TargetActivePosition: target,
		Equity:               equity,
		Reason:               "within_rebalance_threshold",
	}
	if abs(delta) < params.RebalanceThreshold || equity <= 0 || latestPrice <= 0 {
		return output
	}

	tradeValue := abs(delta) * equity * params.OrderFraction
	if delta > 0 {
		if tradeValue > portfolio.Cash {
			tradeValue = portfolio.Cash
		}
		if tradeValue <= 0 {
			return output
		}
		output.Intents = []Intent{{Side: "buy", Quantity: tradeValue / latestPrice, Price: latestPrice, Reason: "increase_active_position"}}
		output.Reason = "increase_active_position"
		return output
	}

	quantity := tradeValue / latestPrice
	if quantity > portfolio.ActivePosition {
		quantity = portfolio.ActivePosition
	}
	if quantity <= 0 {
		return output
	}
	output.Intents = []Intent{{Side: "sell", Quantity: quantity, Price: latestPrice, Reason: "reduce_active_position"}}
	output.Reason = "reduce_active_position"
	return output
}

func normalizeParams(params Params) Params {
	defaults := DefaultParams()
	if params.ShortWindow <= 0 {
		params.ShortWindow = defaults.ShortWindow
	}
	if params.LongWindow <= 0 {
		params.LongWindow = defaults.LongWindow
	}
	if params.ShortWindow > params.LongWindow {
		params.ShortWindow = params.LongWindow
	}
	if params.MinActivePosition < 0 {
		params.MinActivePosition = defaults.MinActivePosition
	}
	if params.MaxActivePosition <= 0 {
		params.MaxActivePosition = defaults.MaxActivePosition
	}
	if params.MaxActivePosition < params.MinActivePosition {
		params.MaxActivePosition = params.MinActivePosition
	}
	if params.RebalanceThreshold <= 0 {
		params.RebalanceThreshold = defaults.RebalanceThreshold
	}
	if params.OrderFraction <= 0 || params.OrderFraction > 1 {
		params.OrderFraction = defaults.OrderFraction
	}
	return params
}

func average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

func clamp(value, minValue, maxValue float64) float64 {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}
