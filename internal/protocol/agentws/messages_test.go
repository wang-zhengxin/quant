package agentws

import "testing"

func TestValidateTradeCommand(t *testing.T) {
	buy := TradeCommand{ClientOrderID: "inst-1-MICRO-1", Action: ActionBuy, Engine: EngineMicro, Symbol: "BTC/USDT", AmountUSDT: 100, LotType: LotTypeFloating}
	if err := ValidateTradeCommand(buy); err != nil {
		t.Fatalf("expected buy command to validate: %v", err)
	}
	sell := TradeCommand{ClientOrderID: "inst-1-MICRO-2", Action: ActionSell, Engine: EngineMicro, Symbol: "BTC/USDT", QtyAsset: 0.01, LotType: LotTypeFloating}
	if err := ValidateTradeCommand(sell); err != nil {
		t.Fatalf("expected sell command to validate: %v", err)
	}
	invalid := buy
	invalid.AmountUSDT = 0
	if err := ValidateTradeCommand(invalid); err == nil {
		t.Fatal("expected invalid buy command to fail")
	}
}

func TestValidateDeltaReport(t *testing.T) {
	report := DeltaReportMessage{
		Type:          TypeDeltaReport,
		ClientOrderID: "inst-1-MICRO-1",
		Balances:      []BalanceSnapshot{{Asset: "USDT", Available: 900, Total: 900}},
		Execution:     &ExecutionFill{ClientOrderID: "inst-1-MICRO-1", Status: ExecutionFilled, Symbol: "BTC/USDT", Action: ActionBuy, FilledQty: 0.001, FilledPrice: 65000},
	}
	if err := ValidateDeltaReport(report); err != nil {
		t.Fatalf("expected report to validate: %v", err)
	}
	report.Execution.ClientOrderID = "other"
	if err := ValidateDeltaReport(report); err == nil {
		t.Fatal("expected mismatched execution to fail")
	}
}

func TestReconnectSnapshot(t *testing.T) {
	report := DeltaReportMessage{Type: TypeDeltaReport, Balances: []BalanceSnapshot{{Asset: "USDT", Available: 1000, Total: 1000}}}
	if !IsReconnectSnapshot(report) {
		t.Fatal("expected empty client order id to be reconnect snapshot")
	}
	if err := ValidateDeltaReport(report); err != nil {
		t.Fatalf("expected reconnect snapshot to validate: %v", err)
	}
}
