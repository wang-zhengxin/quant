package ws

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
	"quantsaas/internal/agent/config"
	"quantsaas/internal/agent/exchange"
	"quantsaas/internal/protocol/agentws"
)

const (
	readTimeout  = 75 * time.Second
	writeTimeout = 5 * time.Second
)

type Client struct {
	cfg        *config.Config
	exchange   exchange.Adapter
	logger     *zap.Logger
	httpClient *http.Client
	dialer     *websocket.Dialer
}

type authResponse struct {
	Token string `json:"token"`
}

func NewClient(cfg *config.Config, adapter exchange.Adapter, logger *zap.Logger) *Client {
	return &Client{cfg: cfg, exchange: adapter, logger: logger, httpClient: &http.Client{Timeout: 10 * time.Second}, dialer: websocket.DefaultDialer}
}

func (c *Client) Run(ctx context.Context) error {
	delay := c.cfg.Agent.ReconnectMinDelay
	for {
		if err := c.runOnce(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			c.logger.Warn("agent connection ended", zap.Error(err), zap.Duration("retry_in", delay))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay *= 2
		if delay > c.cfg.Agent.ReconnectMaxDelay {
			delay = c.cfg.Agent.ReconnectMaxDelay
		}
	}
}

func (c *Client) runOnce(ctx context.Context) error {
	token, err := c.login(ctx)
	if err != nil {
		return err
	}
	conn, err := c.connect(ctx, token)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := c.sendInitialSnapshot(ctx, conn); err != nil {
		return err
	}
	return c.loop(ctx, conn)
}

func (c *Client) login(ctx context.Context) (string, error) {
	payload, err := json.Marshal(map[string]string{"email": c.cfg.SaaS.Email, "password": c.cfg.SaaS.Password})
	if err != nil {
		return "", err
	}
	endpoint := strings.TrimRight(c.cfg.SaaS.BaseURL, "/") + "/api/v1/auth/login"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("login failed: %s", resp.Status)
	}
	var body authResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	if body.Token == "" {
		return "", fmt.Errorf("login response missing token")
	}
	return body.Token, nil
}

func (c *Client) connect(ctx context.Context, token string) (*websocket.Conn, error) {
	wsURL, err := agentWSURL(c.cfg.SaaS.BaseURL)
	if err != nil {
		return nil, err
	}
	conn, _, err := c.dialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return nil, err
	}
	if err := writeJSON(conn, agentws.AuthMessage{Type: agentws.TypeAuth, Token: token, AgentVersion: c.cfg.Agent.Version, APIConfigured: c.exchange.Configured()}); err != nil {
		conn.Close()
		return nil, err
	}
	var result agentws.AuthResultMessage
	if err := readJSON(conn, &result); err != nil {
		conn.Close()
		return nil, err
	}
	if !result.OK {
		conn.Close()
		return nil, fmt.Errorf("websocket auth failed: %s", result.Message)
	}
	return conn, nil
}

func (c *Client) sendInitialSnapshot(ctx context.Context, conn *websocket.Conn) error {
	balances, err := c.exchange.Balances(ctx)
	if err != nil {
		return err
	}
	if err := writeJSON(conn, agentws.DeltaReportMessage{Type: agentws.TypeDeltaReport, Balances: balances}); err != nil {
		return err
	}
	var ack agentws.ReportAckMessage
	if err := readJSON(conn, &ack); err != nil {
		return err
	}
	if !ack.OK {
		return fmt.Errorf("initial snapshot rejected: %s", ack.Message)
	}
	return nil
}

func (c *Client) loop(ctx context.Context, conn *websocket.Conn) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errs := make(chan error, 2)
	var writeMu sync.Mutex
	go c.heartbeatLoop(ctx, conn, &writeMu, errs)
	go c.readLoop(ctx, conn, &writeMu, errs)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errs:
		cancel()
		return err
	}
}

func (c *Client) heartbeatLoop(ctx context.Context, conn *websocket.Conn, writeMu *sync.Mutex, errs chan<- error) {
	ticker := time.NewTicker(c.cfg.Agent.HeartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			writeMu.Lock()
			err := writeJSON(conn, agentws.HeartbeatMessage{Type: agentws.TypeHeartbeat})
			writeMu.Unlock()
			if err != nil {
				errs <- err
				return
			}
		}
	}
}

func (c *Client) readLoop(ctx context.Context, conn *websocket.Conn, writeMu *sync.Mutex, errs chan<- error) {
	for {
		_, raw, err := readMessage(conn)
		if err != nil {
			errs <- err
			return
		}
		var envelope agentws.Envelope
		if err := json.Unmarshal(raw, &envelope); err != nil {
			errs <- err
			return
		}
		switch envelope.Type {
		case agentws.TypeHeartbeatAck:
			continue
		case agentws.TypeCommand:
			if err := c.handleCommand(ctx, conn, writeMu, raw); err != nil {
				errs <- err
				return
			}
		case agentws.TypeReportAck:
			continue
		}
	}
}

func (c *Client) handleCommand(ctx context.Context, conn *websocket.Conn, writeMu *sync.Mutex, raw []byte) error {
	var message agentws.CommandMessage
	if err := json.Unmarshal(raw, &message); err != nil {
		return err
	}
	if err := agentws.ValidateTradeCommand(message.Command); err != nil {
		writeMu.Lock()
		writeErr := writeJSON(conn, agentws.CommandAckMessage{Type: agentws.TypeCommandAck, ClientOrderID: message.Command.ClientOrderID, Accepted: false, Message: err.Error()})
		writeMu.Unlock()
		return writeErr
	}
	writeMu.Lock()
	err := writeJSON(conn, agentws.CommandAckMessage{Type: agentws.TypeCommandAck, ClientOrderID: message.Command.ClientOrderID, Accepted: true})
	writeMu.Unlock()
	if err != nil {
		return err
	}
	go c.executeAndReport(ctx, conn, writeMu, message.Command)
	return nil
}

func (c *Client) executeAndReport(ctx context.Context, conn *websocket.Conn, writeMu *sync.Mutex, command agentws.TradeCommand) {
	result, balances, err := c.exchange.Execute(ctx, command)
	if err != nil {
		c.logger.Warn("execute command", zap.Error(err))
		balances, _ = c.exchange.Balances(ctx)
		result = exchange.OrderResult{ClientOrderID: command.ClientOrderID, Status: agentws.ExecutionFailed, Symbol: command.Symbol, Action: command.Action, Message: err.Error()}
	}
	report := agentws.DeltaReportMessage{
		Type:          agentws.TypeDeltaReport,
		ClientOrderID: command.ClientOrderID,
		Balances:      balances,
		Execution: &agentws.ExecutionFill{
			ClientOrderID: result.ClientOrderID,
			Status:        result.Status,
			Symbol:        result.Symbol,
			Action:        result.Action,
			FilledQty:     result.FilledQty,
			FilledPrice:   result.FilledPrice,
			Fee:           result.Fee,
			Message:       result.Message,
		},
	}
	writeMu.Lock()
	err = writeJSON(conn, report)
	writeMu.Unlock()
	if err != nil {
		c.logger.Warn("send delta report", zap.Error(err))
	}
}

func writeJSON(conn *websocket.Conn, message any) error {
	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	return conn.WriteJSON(message)
}

func readJSON(conn *websocket.Conn, message any) error {
	if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
		return err
	}
	return conn.ReadJSON(message)
}

func readMessage(conn *websocket.Conn) (int, []byte, error) {
	if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
		return 0, nil, err
	}
	return conn.ReadMessage()
}

func agentWSURL(baseURL string) (string, error) {
	parsed, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return "", err
	}
	switch parsed.Scheme {
	case "http":
		parsed.Scheme = "ws"
	case "https":
		parsed.Scheme = "wss"
	default:
		return "", fmt.Errorf("unsupported saas url scheme %q", parsed.Scheme)
	}
	parsed.Path = "/ws/agent"
	parsed.RawQuery = ""
	return parsed.String(), nil
}
