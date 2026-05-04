package ws

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"quantsaas/internal/protocol/agentws"
	"quantsaas/internal/saas/auth"
	"quantsaas/internal/saas/store"
)

var ErrAgentOffline = errors.New("agent offline")

type Hub struct {
	db         *gorm.DB
	jwtManager *auth.Manager
	logger     *zap.Logger
	upgrader   websocket.Upgrader
	conns      map[string]*AgentConn
	mu         sync.RWMutex
}

func NewHub(db *gorm.DB, jwtManager *auth.Manager, logger *zap.Logger) *Hub {
	return &Hub{
		db:         db,
		jwtManager: jwtManager,
		logger:     logger,
		upgrader: websocket.Upgrader{
			CheckOrigin: sameOrigin,
		},
		conns: make(map[string]*AgentConn),
	}
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return parsed.Host == r.Host
}

func (h *Hub) HandleConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Warn("upgrade agent websocket", zap.Error(err))
		return
	}
	agentConn := NewAgentConn(conn)
	if err := conn.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		agentConn.Close()
		return
	}
	var authMsg agentws.AuthMessage
	if err := conn.ReadJSON(&authMsg); err != nil || authMsg.Type != agentws.TypeAuth {
		_ = agentConn.Write(agentws.NewAuthResult(false, "auth required"))
		agentConn.Close()
		return
	}
	claims, err := h.jwtManager.Parse(authMsg.Token)
	if err != nil {
		_ = agentConn.Write(agentws.NewAuthResult(false, "invalid token"))
		agentConn.Close()
		return
	}
	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		agentConn.Close()
		return
	}
	agentConn.UserID = claims.UserID
	agentConn.AgentVersion = authMsg.AgentVersion
	agentConn.APIConfigured = authMsg.APIConfigured
	h.register(claims.UserID, agentConn)
	now := time.Now().UTC()
	if err := store.UpsertAgentRuntime(h.db, claims.UserID, authMsg.AgentVersion, authMsg.APIConfigured, now); err != nil {
		h.logger.Warn("upsert agent runtime", zap.String("user_id", claims.UserID), zap.Error(err))
	}
	if err := h.writeAudit(claims.UserID, "agent_connected", map[string]any{"agentVersion": authMsg.AgentVersion, "apiConfigured": authMsg.APIConfigured}); err != nil {
		h.logger.Warn("write agent connected audit", zap.Error(err))
	}
	if err := agentConn.Write(agentws.NewAuthResult(true, "ok")); err != nil {
		h.unregister(claims.UserID, agentConn)
		return
	}
	h.readLoop(agentConn)
}

func (h *Hub) SendToAgent(userID string, cmd agentws.TradeCommand) error {
	if err := agentws.ValidateTradeCommand(cmd); err != nil {
		return err
	}
	h.mu.RLock()
	conn := h.conns[userID]
	h.mu.RUnlock()
	if conn == nil {
		return ErrAgentOffline
	}
	return conn.Write(agentws.CommandMessage{Type: agentws.TypeCommand, Command: cmd})
}

func (h *Hub) IsOnline(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.conns[userID] != nil
}

func (h *Hub) Close(ctx context.Context) error {
	h.mu.Lock()
	conns := make([]*AgentConn, 0, len(h.conns))
	for userID, conn := range h.conns {
		conns = append(conns, conn)
		delete(h.conns, userID)
	}
	h.mu.Unlock()
	for _, conn := range conns {
		conn.Close()
		_ = store.MarkAgentOffline(h.db, conn.UserID)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func (h *Hub) register(userID string, conn *AgentConn) {
	h.mu.Lock()
	old := h.conns[userID]
	h.conns[userID] = conn
	h.mu.Unlock()
	if old != nil {
		old.Close()
	}
}

func (h *Hub) unregister(userID string, conn *AgentConn) {
	h.mu.Lock()
	isCurrent := h.conns[userID] == conn
	if isCurrent {
		delete(h.conns, userID)
	}
	h.mu.Unlock()
	conn.Close()
	if !isCurrent {
		return
	}
	if err := store.MarkAgentOffline(h.db, userID); err != nil {
		h.logger.Warn("mark agent offline", zap.String("user_id", userID), zap.Error(err))
	}
	if err := h.writeAudit(userID, "agent_disconnected", map[string]any{}); err != nil {
		h.logger.Warn("write agent disconnected audit", zap.Error(err))
	}
}

func (h *Hub) readLoop(conn *AgentConn) {
	defer h.unregister(conn.UserID, conn)
	for {
		envelope, raw, err := conn.ReadEnvelope()
		if err != nil {
			return
		}
		switch envelope.Type {
		case agentws.TypeHeartbeat:
			if err := store.UpsertAgentRuntime(h.db, conn.UserID, conn.AgentVersion, conn.APIConfigured, time.Now().UTC()); err != nil {
				h.logger.Warn("refresh agent heartbeat", zap.Error(err))
			}
			if err := conn.Write(agentws.NewHeartbeatAck()); err != nil {
				return
			}
		case agentws.TypeCommandAck:
			if err := h.handleCommandAck(conn.UserID, raw); err != nil {
				h.logger.Warn("handle command ack", zap.String("user_id", conn.UserID), zap.Error(err))
			}
		case agentws.TypeDeltaReport:
			if err := h.processDeltaReport(conn, raw); err != nil {
				h.logger.Warn("process delta report", zap.String("user_id", conn.UserID), zap.Error(err))
			}
		default:
			h.logger.Warn("unknown agent message", zap.String("type", envelope.Type))
		}
	}
}
