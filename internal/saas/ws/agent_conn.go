package ws

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"quantsaas/internal/protocol/agentws"
)

const (
	readTimeout  = 75 * time.Second
	writeTimeout = 5 * time.Second
)

type AgentConn struct {
	ws            *websocket.Conn
	writeMu       sync.Mutex
	UserID        string
	AgentVersion  string
	APIConfigured bool
}

func NewAgentConn(conn *websocket.Conn) *AgentConn {
	return &AgentConn{ws: conn}
}

func (c *AgentConn) Write(message any) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if err := c.ws.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	return c.ws.WriteJSON(message)
}

func (c *AgentConn) ReadEnvelope() (agentws.Envelope, []byte, error) {
	if err := c.ws.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
		return agentws.Envelope{}, nil, err
	}
	_, raw, err := c.ws.ReadMessage()
	if err != nil {
		return agentws.Envelope{}, nil, err
	}
	var envelope agentws.Envelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return agentws.Envelope{}, raw, err
	}
	return envelope, raw, nil
}

func (c *AgentConn) Close() {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_ = c.ws.SetWriteDeadline(time.Now().Add(writeTimeout))
	_ = c.ws.Close()
}
