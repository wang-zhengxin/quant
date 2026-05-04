package ws

import (
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
	"quantsaas/internal/protocol/agentws"
	"quantsaas/internal/saas/store"
)

func (h *Hub) handleCommandAck(userID string, raw []byte) error {
	var ack agentws.CommandAckMessage
	if err := json.Unmarshal(raw, &ack); err != nil {
		return err
	}
	if ack.ClientOrderID == "" {
		return fmt.Errorf("client_order_id is required")
	}
	now := time.Now().UTC()
	updates := map[string]any{"acked_at": now}
	if !ack.Accepted {
		updates["status"] = store.ExecutionStatusFailed
		updates["failure_reason"] = ack.Message
		updates["filled_at"] = now
	}
	result := h.db.Model(&store.SpotExecution{}).
		Where("client_order_id = ? AND status = ?", ack.ClientOrderID, store.ExecutionStatusPending).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("pending execution not found for %s", ack.ClientOrderID)
	}
	return h.writeAudit(userID, "agent_command_ack", map[string]any{"clientOrderId": ack.ClientOrderID, "accepted": ack.Accepted, "message": ack.Message})
}

func (h *Hub) processDeltaReport(conn *AgentConn, raw []byte) error {
	var report agentws.DeltaReportMessage
	if err := json.Unmarshal(raw, &report); err != nil {
		_ = conn.Write(agentws.NewReportAck("", false, "invalid report"))
		return err
	}
	if err := agentws.ValidateDeltaReport(report); err != nil {
		_ = conn.Write(agentws.NewReportAck(report.ClientOrderID, false, err.Error()))
		return err
	}
	if agentws.IsReconnectSnapshot(report) {
		if err := h.applyBalanceSnapshot(conn.UserID, report.Balances); err != nil {
			_ = conn.Write(agentws.NewReportAck(report.ClientOrderID, false, "snapshot failed"))
			return err
		}
		if err := h.writeAudit(conn.UserID, "agent_reconnect_snapshot", map[string]any{"balances": report.Balances}); err != nil {
			return err
		}
		return conn.Write(agentws.NewReportAck(report.ClientOrderID, true, "ok"))
	}
	if err := h.applyExecutionReport(conn.UserID, report); err != nil {
		_ = conn.Write(agentws.NewReportAck(report.ClientOrderID, false, "report failed"))
		return err
	}
	return conn.Write(agentws.NewReportAck(report.ClientOrderID, true, "ok"))
}

func (h *Hub) applyBalanceSnapshot(userID string, balances []agentws.BalanceSnapshot) error {
	instance, err := store.FindSingleRunningInstanceForUser(h.db, userID)
	if err == gorm.ErrRecordNotFound {
		return nil
	}
	if err != nil {
		return err
	}
	return h.db.Transaction(func(tx *gorm.DB) error {
		if err := store.EnsurePortfolioState(tx, instance); err != nil {
			return err
		}
		return updatePortfolioFromBalances(tx, instance, balances, 0, nil)
	})
}

func (h *Hub) applyExecutionReport(userID string, report agentws.DeltaReportMessage) error {
	execution, err := store.FindPendingExecutionByClientOrderID(h.db, report.ClientOrderID)
	if err != nil {
		return err
	}
	var instance store.StrategyInstance
	if err := h.db.First(&instance, "id = ? AND user_id = ?", execution.InstanceID, userID).Error; err != nil {
		return err
	}
	now := time.Now().UTC()
	return h.db.Transaction(func(tx *gorm.DB) error {
		if err := store.EnsurePortfolioState(tx, instance); err != nil {
			return err
		}
		if report.Execution.Status == agentws.ExecutionFilled {
			var executionForPortfolio *store.SpotExecution
			execution.Quantity = report.Execution.FilledQty
			executionForPortfolio = &execution
			if err := updatePortfolioFromBalances(tx, instance, report.Balances, report.Execution.FilledPrice, executionForPortfolio); err != nil {
				return err
			}
		}
		updates := map[string]any{"updated_at": now}
		if report.Execution.Status == agentws.ExecutionFilled {
			updates["status"] = store.ExecutionStatusFilled
			updates["quantity"] = report.Execution.FilledQty
			updates["price"] = report.Execution.FilledPrice
			updates["filled_at"] = now
		} else {
			updates["status"] = store.ExecutionStatusFailed
			updates["failure_reason"] = report.Execution.Message
			updates["filled_at"] = now
		}
		result := tx.Model(&store.SpotExecution{}).Where("id = ? AND status = ?", execution.ID, store.ExecutionStatusPending).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return fmt.Errorf("pending execution not found for %s", execution.ClientOrderID)
		}
		if report.Execution.Status == agentws.ExecutionFilled {
			record := store.TradeRecord{
				ID:            fmt.Sprintf("trade-%s", execution.ID),
				InstanceID:    execution.InstanceID,
				ClientOrderID: execution.ClientOrderID,
				Side:          execution.Side,
				Engine:        execution.Engine,
				LotType:       execution.LotType,
				Symbol:        report.Execution.Symbol,
				Quantity:      report.Execution.FilledQty,
				Price:         report.Execution.FilledPrice,
				Fee:           report.Execution.Fee,
				ExecutedAt:    now,
			}
			if err := tx.Create(&record).Error; err != nil {
				return err
			}
		}
		return h.writeAuditTx(tx, userID, "agent_delta_report", map[string]any{"clientOrderId": report.ClientOrderID, "status": report.Execution.Status})
	})
}

func updatePortfolioFromBalances(db *gorm.DB, instance store.StrategyInstance, balances []agentws.BalanceSnapshot, fallbackPrice float64, execution *store.SpotExecution) error {
	usdt := totalForAsset(balances, "USDT")
	price := fallbackPrice
	if price <= 0 {
		price = latestExecutionPrice(db, instance.ID)
	}
	var portfolio store.PortfolioState
	if err := db.First(&portfolio, "instance_id = ?", instance.ID).Error; err != nil {
		return err
	}
	floatBTC := portfolio.FloatBTC
	if execution != nil {
		switch execution.Side {
		case agentws.ActionBuy:
			floatBTC += execution.Quantity
		case agentws.ActionSell:
			floatBTC -= execution.Quantity
			if floatBTC < 0 {
				floatBTC = 0
			}
		}
	} else if totalBase, ok := balanceTotalForAsset(balances, baseAsset(instance.Symbol)); ok {
		floatBTC = totalBase - portfolio.DeadBTC - portfolio.ColdSealedBTC
		if floatBTC < 0 {
			floatBTC = 0
		}
	}
	totalEquity := usdt
	if price > 0 {
		totalEquity += (portfolio.DeadBTC + floatBTC + portfolio.ColdSealedBTC) * price
	}
	updates := map[string]any{
		"usdt_balance": usdt,
		"float_btc":    floatBTC,
		"total_equity": totalEquity,
		"updated_at":   time.Now().UTC(),
	}
	if err := db.Model(&store.PortfolioState{}).Where("instance_id = ?", instance.ID).Updates(updates).Error; err != nil {
		return err
	}
	return db.Model(&store.StrategyInstance{}).Where("id = ?", instance.ID).Updates(map[string]any{
		"total_assets":    totalEquity,
		"active_position": floatBTC,
		"available_funds": usdt,
	}).Error
}

func balanceTotalForAsset(balances []agentws.BalanceSnapshot, asset string) (float64, bool) {
	for _, balance := range balances {
		if balance.Asset == asset {
			return balance.Total, true
		}
	}
	return 0, false
}

func latestExecutionPrice(db *gorm.DB, instanceID string) float64 {
	var execution store.SpotExecution
	if err := db.Where("instance_id = ? AND price > 0", instanceID).Order("updated_at desc").First(&execution).Error; err == nil {
		return execution.Price
	}
	return 0
}

func totalForAsset(balances []agentws.BalanceSnapshot, asset string) float64 {
	for _, balance := range balances {
		if balance.Asset == asset {
			return balance.Total
		}
	}
	return 0
}

func baseAsset(symbol string) string {
	for i, r := range symbol {
		if r == '/' {
			return symbol[:i]
		}
	}
	return symbol
}

func (h *Hub) writeAudit(userID, action string, payload map[string]any) error {
	return h.writeAuditTx(h.db, userID, action, payload)
}

func (h *Hub) writeAuditTx(db *gorm.DB, userID, action string, payload map[string]any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return db.Create(&store.AuditLog{ID: fmt.Sprintf("audit-%s-%d", action, now.UnixNano()), UserID: userID, Action: action, Payload: datatypes.JSON(raw), CreatedAt: now}).Error
}
