package ws

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"quantsaas/internal/protocol/agentws"
	"quantsaas/internal/saas/auth"
	"quantsaas/internal/saas/store"
)

func TestHubRejectsCrossOriginWebSocket(t *testing.T) {
	db := newHubTestDB(t)
	manager := auth.NewManager("secret", "issuer", time.Hour)
	hub := NewHub(db, manager, zap.NewNop())
	server := newHubTestServer(hub)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	_, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{"Origin": []string{"http://evil.example"}})
	if err == nil {
		t.Fatal("expected cross-origin websocket dial to fail")
	}
}

func TestHubRejectsInvalidFirstMessage(t *testing.T) {
	db := newHubTestDB(t)
	manager := auth.NewManager("secret", "issuer", time.Hour)
	hub := NewHub(db, manager, zap.NewNop())
	server := newHubTestServer(hub)
	defer server.Close()

	conn := dialHub(t, server.URL)
	defer conn.Close()
	if err := conn.WriteJSON(agentws.HeartbeatMessage{Type: agentws.TypeHeartbeat}); err != nil {
		t.Fatalf("write heartbeat: %v", err)
	}
	var result agentws.AuthResultMessage
	if err := conn.ReadJSON(&result); err != nil {
		t.Fatalf("read auth result: %v", err)
	}
	if result.OK {
		t.Fatal("expected invalid first message to be rejected")
	}
}

func TestHubHeartbeatUpdatesRuntime(t *testing.T) {
	db := newHubTestDB(t)
	manager := auth.NewManager("secret", "issuer", time.Hour)
	hub := NewHub(db, manager, zap.NewNop())
	server := newHubTestServer(hub)
	defer server.Close()

	conn := authenticatedHubConn(t, server.URL, manager, "user-1", "agent-test", true)
	defer conn.Close()
	if !hub.IsOnline("user-1") {
		t.Fatal("expected user to be online")
	}
	if err := conn.WriteJSON(agentws.HeartbeatMessage{Type: agentws.TypeHeartbeat}); err != nil {
		t.Fatalf("write heartbeat: %v", err)
	}
	var ack agentws.HeartbeatAckMessage
	if err := conn.ReadJSON(&ack); err != nil {
		t.Fatalf("read heartbeat ack: %v", err)
	}
	if ack.Type != agentws.TypeHeartbeatAck {
		t.Fatalf("ack type = %q, want %q", ack.Type, agentws.TypeHeartbeatAck)
	}
	runtime, err := store.GetAgentRuntime(db, "user-1")
	if err != nil {
		t.Fatalf("get runtime: %v", err)
	}
	if !runtime.AgentOnline || !runtime.APIConfigured || runtime.AgentVersion != "agent-test" {
		t.Fatalf("unexpected runtime: %+v", runtime)
	}
}

func TestHubSendToOfflineAgent(t *testing.T) {
	db := newHubTestDB(t)
	manager := auth.NewManager("secret", "issuer", time.Hour)
	hub := NewHub(db, manager, zap.NewNop())
	err := hub.SendToAgent("missing", agentws.TradeCommand{ClientOrderID: "order-1", Action: agentws.ActionBuy, Engine: agentws.EngineMicro, Symbol: "BTC/USDT", AmountUSDT: 100, LotType: agentws.LotTypeFloating})
	if err != ErrAgentOffline {
		t.Fatalf("SendToAgent error = %v, want %v", err, ErrAgentOffline)
	}
}

func TestHubReplacesDuplicateConnection(t *testing.T) {
	db := newHubTestDB(t)
	manager := auth.NewManager("secret", "issuer", time.Hour)
	hub := NewHub(db, manager, zap.NewNop())
	server := newHubTestServer(hub)
	defer server.Close()

	first := authenticatedHubConn(t, server.URL, manager, "user-1", "agent-a", true)
	defer first.Close()
	second := authenticatedHubConn(t, server.URL, manager, "user-1", "agent-b", true)
	defer second.Close()

	if err := hub.SendToAgent("user-1", agentws.TradeCommand{ClientOrderID: "order-1", Action: agentws.ActionBuy, Engine: agentws.EngineMicro, Symbol: "BTC/USDT", AmountUSDT: 100, LotType: agentws.LotTypeFloating}); err != nil {
		t.Fatalf("send command: %v", err)
	}
	var msg agentws.CommandMessage
	if err := second.ReadJSON(&msg); err != nil {
		t.Fatalf("second connection did not receive command: %v", err)
	}
	if msg.Command.ClientOrderID != "order-1" {
		t.Fatalf("command id = %q, want order-1", msg.Command.ClientOrderID)
	}
}

func TestHubDeltaReportUpdatesExecutionPortfolioAndTradeRecord(t *testing.T) {
	db := newHubTestDB(t)
	seedHubInstance(t, db)
	execution := store.SpotExecution{ID: "exec-1", InstanceID: "inst-1", ClientOrderID: "order-1", Status: store.ExecutionStatusPending, Side: agentws.ActionBuy, Engine: agentws.EngineMicro, LotType: agentws.LotTypeFloating, Symbol: "BTC/USDT", AmountUSDT: 100, Price: 100, Reason: "test", BarTime: time.Now().UTC()}
	if err := db.Create(&execution).Error; err != nil {
		t.Fatalf("seed execution: %v", err)
	}
	manager := auth.NewManager("secret", "issuer", time.Hour)
	hub := NewHub(db, manager, zap.NewNop())
	server := newHubTestServer(hub)
	defer server.Close()
	conn := authenticatedHubConn(t, server.URL, manager, "user-1", "agent-test", true)
	defer conn.Close()

	report := agentws.DeltaReportMessage{
		Type:          agentws.TypeDeltaReport,
		ClientOrderID: "order-1",
		Balances:      []agentws.BalanceSnapshot{{Asset: "USDT", Available: 900, Total: 900}, {Asset: "BTC", Available: 1, Total: 1}},
		Execution:     &agentws.ExecutionFill{ClientOrderID: "order-1", Status: agentws.ExecutionFilled, Symbol: "BTC/USDT", Action: agentws.ActionBuy, FilledQty: 1, FilledPrice: 100, Fee: 0.1},
	}
	if err := conn.WriteJSON(report); err != nil {
		t.Fatalf("write report: %v", err)
	}
	var ack agentws.ReportAckMessage
	if err := conn.ReadJSON(&ack); err != nil {
		t.Fatalf("read report ack: %v", err)
	}
	if !ack.OK || ack.ClientOrderID != "order-1" {
		t.Fatalf("unexpected report ack: %+v", ack)
	}
	var updated store.SpotExecution
	if err := db.First(&updated, "id = ?", execution.ID).Error; err != nil {
		t.Fatalf("read execution: %v", err)
	}
	if updated.Status != store.ExecutionStatusFilled || updated.FilledAt == nil {
		t.Fatalf("unexpected execution: %+v", updated)
	}
	var portfolio store.PortfolioState
	if err := db.First(&portfolio, "instance_id = ?", "inst-1").Error; err != nil {
		t.Fatalf("read portfolio: %v", err)
	}
	if portfolio.USDTBalance != 900 || portfolio.FloatBTC != 1 || portfolio.DeadBTC != 2 || portfolio.ColdSealedBTC != 3 || portfolio.TotalEquity != 1500 {
		t.Fatalf("unexpected portfolio: %+v", portfolio)
	}
	var records int64
	if err := db.Model(&store.TradeRecord{}).Where("client_order_id = ?", "order-1").Count(&records).Error; err != nil {
		t.Fatalf("count trade records: %v", err)
	}
	if records != 1 {
		t.Fatalf("trade records = %d, want 1", records)
	}
}

func TestHubReconnectSnapshotReconcilesFloatingBalance(t *testing.T) {
	db := newHubTestDB(t)
	seedHubInstance(t, db)
	if err := db.Model(&store.PortfolioState{}).Where("instance_id = ?", "inst-1").Update("float_btc", 10.0).Error; err != nil {
		t.Fatalf("seed floating balance: %v", err)
	}
	manager := auth.NewManager("secret", "issuer", time.Hour)
	hub := NewHub(db, manager, zap.NewNop())
	server := newHubTestServer(hub)
	defer server.Close()
	conn := authenticatedHubConn(t, server.URL, manager, "user-1", "agent-test", true)
	defer conn.Close()

	report := agentws.DeltaReportMessage{
		Type:     agentws.TypeDeltaReport,
		Balances: []agentws.BalanceSnapshot{{Asset: "USDT", Available: 900, Total: 900}, {Asset: "BTC", Available: 6, Total: 6}},
	}
	if err := conn.WriteJSON(report); err != nil {
		t.Fatalf("write snapshot: %v", err)
	}
	var ack agentws.ReportAckMessage
	if err := conn.ReadJSON(&ack); err != nil {
		t.Fatalf("read report ack: %v", err)
	}
	if !ack.OK {
		t.Fatalf("unexpected report ack: %+v", ack)
	}
	var portfolio store.PortfolioState
	if err := db.First(&portfolio, "instance_id = ?", "inst-1").Error; err != nil {
		t.Fatalf("read portfolio: %v", err)
	}
	if portfolio.USDTBalance != 900 || portfolio.FloatBTC != 1 || portfolio.DeadBTC != 2 || portfolio.ColdSealedBTC != 3 {
		t.Fatalf("unexpected portfolio: %+v", portfolio)
	}
}

func TestHubFailedDeltaReportTerminatesPendingExecution(t *testing.T) {
	db := newHubTestDB(t)
	seedHubInstance(t, db)
	execution := store.SpotExecution{ID: "exec-failed", InstanceID: "inst-1", ClientOrderID: "order-failed", Status: store.ExecutionStatusPending, Side: agentws.ActionBuy, Engine: agentws.EngineMicro, LotType: agentws.LotTypeFloating, Symbol: "BTC/USDT", AmountUSDT: 100, Price: 100, Reason: "test", BarTime: time.Now().UTC()}
	if err := db.Create(&execution).Error; err != nil {
		t.Fatalf("seed execution: %v", err)
	}
	manager := auth.NewManager("secret", "issuer", time.Hour)
	hub := NewHub(db, manager, zap.NewNop())
	server := newHubTestServer(hub)
	defer server.Close()
	conn := authenticatedHubConn(t, server.URL, manager, "user-1", "agent-test", true)
	defer conn.Close()

	report := agentws.DeltaReportMessage{Type: agentws.TypeDeltaReport, ClientOrderID: "order-failed", Execution: &agentws.ExecutionFill{ClientOrderID: "order-failed", Status: agentws.ExecutionFailed, Symbol: "BTC/USDT", Action: agentws.ActionBuy, Message: "adapter error"}}
	if err := conn.WriteJSON(report); err != nil {
		t.Fatalf("write report: %v", err)
	}
	var ack agentws.ReportAckMessage
	if err := conn.ReadJSON(&ack); err != nil {
		t.Fatalf("read report ack: %v", err)
	}
	if !ack.OK || ack.ClientOrderID != "order-failed" {
		t.Fatalf("unexpected report ack: %+v", ack)
	}
	var updated store.SpotExecution
	if err := db.First(&updated, "id = ?", execution.ID).Error; err != nil {
		t.Fatalf("read execution: %v", err)
	}
	if updated.Status != store.ExecutionStatusFailed || updated.FailureReason != "adapter error" || updated.FilledAt == nil {
		t.Fatalf("unexpected execution: %+v", updated)
	}
	var records int64
	if err := db.Model(&store.TradeRecord{}).Where("client_order_id = ?", "order-failed").Count(&records).Error; err != nil {
		t.Fatalf("count trade records: %v", err)
	}
	if records != 0 {
		t.Fatalf("trade records = %d, want 0", records)
	}
}

func newHubTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := store.AutoMigrate(db); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	if err := db.Create(&store.SystemRuntime{ID: "default", EngineStatus: "paused", AgentVersion: "test"}).Error; err != nil {
		t.Fatalf("seed system runtime: %v", err)
	}
	return db
}

func newHubTestServer(hub *Hub) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(hub.HandleConnection))
	server.Config.RegisterOnShutdown(func() {
		_ = hub.Close(context.Background())
	})
	return server
}

func dialHub(t *testing.T, url string) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(url, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	return conn
}

func authenticatedHubConn(t *testing.T, url string, manager *auth.Manager, userID, version string, configured bool) *websocket.Conn {
	t.Helper()
	token, err := manager.Create(userID, userID+"@example.com", "lab")
	if err != nil {
		t.Fatalf("create token: %v", err)
	}
	conn := dialHub(t, url)
	if err := conn.WriteJSON(agentws.AuthMessage{Type: agentws.TypeAuth, Token: token, AgentVersion: version, APIConfigured: configured}); err != nil {
		t.Fatalf("write auth: %v", err)
	}
	var result agentws.AuthResultMessage
	if err := conn.ReadJSON(&result); err != nil {
		t.Fatalf("read auth result: %v", err)
	}
	if !result.OK {
		t.Fatalf("auth rejected: %+v", result)
	}
	return conn
}

func seedHubInstance(t *testing.T, db *gorm.DB) {
	t.Helper()
	instance := store.StrategyInstance{ID: "inst-1", UserID: "user-1", TemplateID: "dynamic-balance-btc", Name: "Test", Symbol: "BTC/USDT", Status: "running", TotalAssets: 1000, AvailableFunds: 1000}
	if err := db.Create(&instance).Error; err != nil {
		t.Fatalf("seed instance: %v", err)
	}
	if err := store.EnsurePortfolioState(db, instance); err != nil {
		t.Fatalf("ensure portfolio: %v", err)
	}
	if err := db.Model(&store.PortfolioState{}).Where("instance_id = ?", instance.ID).Updates(map[string]any{"dead_btc": 2.0, "cold_sealed_btc": 3.0}).Error; err != nil {
		t.Fatalf("seed portfolio buckets: %v", err)
	}
}
