package ws

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
	agentconfig "quantsaas/internal/agent/config"
	"quantsaas/internal/agent/exchange"
	"quantsaas/internal/protocol/agentws"
)

func TestAgentWSURL(t *testing.T) {
	got, err := agentWSURL("http://127.0.0.1:8080")
	if err != nil {
		t.Fatalf("agentWSURL returned error: %v", err)
	}
	if got != "ws://127.0.0.1:8080/ws/agent" {
		t.Fatalf("agentWSURL = %q", got)
	}
}

func TestClientInitialSnapshotAfterAuth(t *testing.T) {
	server := newAgentWSTestServer(t, func(t *testing.T, conn *websocket.Conn) {
		var auth agentws.AuthMessage
		if err := conn.ReadJSON(&auth); err != nil {
			t.Fatalf("read auth: %v", err)
		}
		if auth.Type != agentws.TypeAuth || auth.Token != "jwt-token" || auth.AgentVersion == "" || !auth.APIConfigured {
			t.Fatalf("unexpected auth: %+v", auth)
		}
		if err := conn.WriteJSON(agentws.NewAuthResult(true, "ok")); err != nil {
			t.Fatalf("write auth result: %v", err)
		}
		var report agentws.DeltaReportMessage
		if err := conn.ReadJSON(&report); err != nil {
			t.Fatalf("read initial report: %v", err)
		}
		if !agentws.IsReconnectSnapshot(report) || len(report.Balances) == 0 {
			t.Fatalf("unexpected initial report: %+v", report)
		}
		if err := conn.WriteJSON(agentws.NewReportAck("", true, "ok")); err != nil {
			t.Fatalf("write report ack: %v", err)
		}
	})
	defer server.Close()

	client := newTestClient(server.URL)
	client.httpClient = server.Client()
	client.dialer = websocket.DefaultDialer
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	conn, err := client.connect(ctx, "jwt-token")
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close()
	if err := client.sendInitialSnapshot(ctx, conn); err != nil {
		t.Fatalf("send initial snapshot: %v", err)
	}
}

func TestClientCommandAckBeforeDeltaReport(t *testing.T) {
	server := newCommandServer(t, func(t *testing.T, report agentws.DeltaReportMessage) {
		if report.ClientOrderID != "order-1" || report.Execution == nil || report.Execution.Status != agentws.ExecutionFilled {
			t.Fatalf("unexpected delta report: %+v", report)
		}
	})
	defer server.Close()

	client := newTestClient(server.URL)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := client.runOnce(ctx); err == nil {
		t.Fatal("expected connection to end after server closes")
	}
}

func TestClientReportsFailedDeltaOnExecutionError(t *testing.T) {
	server := newCommandServer(t, func(t *testing.T, report agentws.DeltaReportMessage) {
		if report.Execution == nil || report.Execution.Status != agentws.ExecutionFailed || report.Execution.Message == "" {
			t.Fatalf("unexpected failed delta report: %+v", report)
		}
	})
	defer server.Close()

	client := newTestClient(server.URL)
	client.exchange = failingAdapter{}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := client.runOnce(ctx); err == nil {
		t.Fatal("expected connection to end after server closes")
	}
}

func TestClientHeartbeatLoop(t *testing.T) {
	server := newAgentWSTestServer(t, func(t *testing.T, conn *websocket.Conn) {
		var auth agentws.AuthMessage
		if err := conn.ReadJSON(&auth); err != nil {
			t.Fatalf("read auth: %v", err)
		}
		if err := conn.WriteJSON(agentws.NewAuthResult(true, "ok")); err != nil {
			t.Fatalf("write auth result: %v", err)
		}
		var snapshot agentws.DeltaReportMessage
		if err := conn.ReadJSON(&snapshot); err != nil {
			t.Fatalf("read snapshot: %v", err)
		}
		if err := conn.WriteJSON(agentws.NewReportAck("", true, "ok")); err != nil {
			t.Fatalf("write snapshot ack: %v", err)
		}
		var heartbeat agentws.HeartbeatMessage
		if err := conn.ReadJSON(&heartbeat); err != nil {
			t.Fatalf("read heartbeat: %v", err)
		}
		if heartbeat.Type != agentws.TypeHeartbeat {
			t.Fatalf("unexpected heartbeat: %+v", heartbeat)
		}
	})
	defer server.Close()

	client := newTestClient(server.URL)
	client.cfg.Agent.HeartbeatInterval = 10 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_ = client.runOnce(ctx)
}

func newCommandServer(t *testing.T, assertReport func(*testing.T, agentws.DeltaReportMessage)) *httptest.Server {
	t.Helper()
	seenAck := false
	return newAgentWSTestServer(t, func(t *testing.T, conn *websocket.Conn) {
		var auth agentws.AuthMessage
		if err := conn.ReadJSON(&auth); err != nil {
			t.Fatalf("read auth: %v", err)
		}
		if err := conn.WriteJSON(agentws.NewAuthResult(true, "ok")); err != nil {
			t.Fatalf("write auth result: %v", err)
		}
		var snapshot agentws.DeltaReportMessage
		if err := conn.ReadJSON(&snapshot); err != nil {
			t.Fatalf("read snapshot: %v", err)
		}
		if err := conn.WriteJSON(agentws.NewReportAck("", true, "ok")); err != nil {
			t.Fatalf("write snapshot ack: %v", err)
		}
		command := agentws.CommandMessage{Type: agentws.TypeCommand, Command: agentws.TradeCommand{ClientOrderID: "order-1", Action: agentws.ActionBuy, Engine: agentws.EngineMicro, Symbol: "BTC/USDT", AmountUSDT: 100, LotType: agentws.LotTypeFloating}}
		if err := conn.WriteJSON(command); err != nil {
			t.Fatalf("write command: %v", err)
		}
		var ack agentws.CommandAckMessage
		if err := conn.ReadJSON(&ack); err != nil {
			t.Fatalf("read command ack: %v", err)
		}
		if ack.Type != agentws.TypeCommandAck || !ack.Accepted || ack.ClientOrderID != "order-1" {
			t.Fatalf("unexpected command ack: %+v", ack)
		}
		seenAck = true
		var report agentws.DeltaReportMessage
		if err := conn.ReadJSON(&report); err != nil {
			t.Fatalf("read delta report: %v", err)
		}
		if !seenAck {
			t.Fatal("delta report arrived before command ack")
		}
		assertReport(t, report)
	})
}

func newAgentWSTestServer(t *testing.T, handler func(*testing.T, *websocket.Conn)) *httptest.Server {
	t.Helper()
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/auth/login" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"token":"jwt-token"}`))
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Fatalf("upgrade: %v", err)
		}
		defer conn.Close()
		handler(t, conn)
	}))
}

func newTestClient(baseURL string) *Client {
	cfg := &agentconfig.Config{
		SaaS: agentconfig.SaaSConfig{BaseURL: baseURL, Email: "agent@example.com", Password: "password"},
		Agent: agentconfig.AgentConfig{
			Version:           "test-agent",
			HeartbeatInterval: 30 * time.Second,
			ReconnectMinDelay: time.Millisecond,
			ReconnectMaxDelay: time.Millisecond,
		},
	}
	adapter := exchange.NewSimulated(1000, 0, 100)
	return NewClient(cfg, adapter, zap.NewNop())
}

type failingAdapter struct{}

func (failingAdapter) Configured() bool { return true }

func (failingAdapter) Balances(ctx context.Context) ([]agentws.BalanceSnapshot, error) {
	return []agentws.BalanceSnapshot{{Asset: "USDT", Available: 1000, Total: 1000}}, nil
}

func (failingAdapter) Execute(ctx context.Context, command agentws.TradeCommand) (exchange.OrderResult, []agentws.BalanceSnapshot, error) {
	return exchange.OrderResult{}, nil, fmt.Errorf("adapter failed")
}
