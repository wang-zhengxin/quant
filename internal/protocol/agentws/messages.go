package agentws

import "fmt"

const (
	TypeAuth         = "auth"
	TypeAuthResult   = "auth_result"
	TypeHeartbeat    = "heartbeat"
	TypeHeartbeatAck = "heartbeat_ack"
	TypeCommand      = "command"
	TypeCommandAck   = "command_ack"
	TypeDeltaReport  = "delta_report"
	TypeReportAck    = "report_ack"

	ActionBuy  = "BUY"
	ActionSell = "SELL"

	EngineMacro = "MACRO"
	EngineMicro = "MICRO"

	LotTypeDeadStack = "DEAD_STACK"
	LotTypeFloating  = "FLOATING"

	ExecutionFilled = "filled"
	ExecutionFailed = "failed"
)

type Envelope struct {
	Type string `json:"type"`
}

type AuthMessage struct {
	Type          string `json:"type"`
	Token         string `json:"token"`
	AgentVersion  string `json:"agentVersion"`
	APIConfigured bool   `json:"apiConfigured"`
}

type AuthResultMessage struct {
	Type    string `json:"type"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

type HeartbeatMessage struct {
	Type string `json:"type"`
}

type HeartbeatAckMessage struct {
	Type string `json:"type"`
}

type TradeCommand struct {
	ClientOrderID string  `json:"clientOrderId"`
	Action        string  `json:"action"`
	Engine        string  `json:"engine"`
	Symbol        string  `json:"symbol"`
	AmountUSDT    float64 `json:"amountUsdt,omitempty"`
	QtyAsset      float64 `json:"qtyAsset,omitempty"`
	LotType       string  `json:"lotType"`
}

type CommandMessage struct {
	Type    string       `json:"type"`
	Command TradeCommand `json:"command"`
}

type CommandAckMessage struct {
	Type          string `json:"type"`
	ClientOrderID string `json:"clientOrderId"`
	Accepted      bool   `json:"accepted"`
	Message       string `json:"message,omitempty"`
}

type BalanceSnapshot struct {
	Asset     string  `json:"asset"`
	Available float64 `json:"available"`
	Total     float64 `json:"total"`
}

type ExecutionFill struct {
	ClientOrderID string  `json:"clientOrderId"`
	Status        string  `json:"status"`
	Symbol        string  `json:"symbol"`
	Action        string  `json:"action"`
	FilledQty     float64 `json:"filledQty"`
	FilledPrice   float64 `json:"filledPrice"`
	Fee           float64 `json:"fee"`
	Message       string  `json:"message,omitempty"`
}

type DeltaReportMessage struct {
	Type          string            `json:"type"`
	ClientOrderID string            `json:"clientOrderId"`
	Balances      []BalanceSnapshot `json:"balances"`
	Execution     *ExecutionFill    `json:"execution,omitempty"`
}

type ReportAckMessage struct {
	Type          string `json:"type"`
	ClientOrderID string `json:"clientOrderId"`
	OK            bool   `json:"ok"`
	Message       string `json:"message,omitempty"`
}

func NewAuthResult(ok bool, message string) AuthResultMessage {
	return AuthResultMessage{Type: TypeAuthResult, OK: ok, Message: message}
}

func NewHeartbeatAck() HeartbeatAckMessage {
	return HeartbeatAckMessage{Type: TypeHeartbeatAck}
}

func NewReportAck(clientOrderID string, ok bool, message string) ReportAckMessage {
	return ReportAckMessage{Type: TypeReportAck, ClientOrderID: clientOrderID, OK: ok, Message: message}
}

func ValidateTradeCommand(command TradeCommand) error {
	if command.ClientOrderID == "" {
		return fmt.Errorf("client_order_id is required")
	}
	if command.Symbol == "" {
		return fmt.Errorf("symbol is required")
	}
	if command.Engine != EngineMacro && command.Engine != EngineMicro {
		return fmt.Errorf("invalid engine %q", command.Engine)
	}
	if command.LotType != LotTypeDeadStack && command.LotType != LotTypeFloating {
		return fmt.Errorf("invalid lot_type %q", command.LotType)
	}
	switch command.Action {
	case ActionBuy:
		if command.AmountUSDT <= 0 {
			return fmt.Errorf("buy command requires positive amount_usdt")
		}
	case ActionSell:
		if command.QtyAsset <= 0 {
			return fmt.Errorf("sell command requires positive qty_asset")
		}
	default:
		return fmt.Errorf("invalid action %q", command.Action)
	}
	return nil
}

func ValidateDeltaReport(report DeltaReportMessage) error {
	if report.Type != "" && report.Type != TypeDeltaReport {
		return fmt.Errorf("invalid report type %q", report.Type)
	}
	if IsReconnectSnapshot(report) {
		if len(report.Balances) == 0 {
			return fmt.Errorf("balances are required")
		}
		return nil
	}
	if report.Execution == nil {
		return fmt.Errorf("execution is required")
	}
	if report.Execution.ClientOrderID != report.ClientOrderID {
		return fmt.Errorf("execution client_order_id mismatch")
	}
	if report.Execution.Status != ExecutionFilled && report.Execution.Status != ExecutionFailed {
		return fmt.Errorf("invalid execution status %q", report.Execution.Status)
	}
	if report.Execution.Status == ExecutionFilled {
		if len(report.Balances) == 0 {
			return fmt.Errorf("balances are required")
		}
		if report.Execution.Symbol == "" {
			return fmt.Errorf("execution symbol is required")
		}
		if report.Execution.Action != ActionBuy && report.Execution.Action != ActionSell {
			return fmt.Errorf("invalid execution action %q", report.Execution.Action)
		}
		if report.Execution.FilledQty <= 0 || report.Execution.FilledPrice <= 0 {
			return fmt.Errorf("filled execution requires positive qty and price")
		}
	}
	return nil
}

func IsReconnectSnapshot(report DeltaReportMessage) bool {
	return report.ClientOrderID == ""
}
