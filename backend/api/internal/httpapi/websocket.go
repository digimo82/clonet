package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/digimo82/clonet/backend/api/internal/device"
	"github.com/gorilla/websocket"
)

const (
	gatewayReadLimit = 4 << 10
	gatewayReadWait  = 75 * time.Second
	gatewayPingEvery = 25 * time.Second
	gatewayWriteWait = 5 * time.Second
)

type presenceRepository interface {
	MarkOnline(context.Context, string, string) error
	MarkOffline(context.Context, string, string) error
	UpdateCapabilities(context.Context, string, string, device.CapabilityReport) error
	TouchPresence(context.Context, string, string) error
}

type gatewayMessage struct {
	Type         string                   `json:"type"`
	Capabilities *device.CapabilityReport `json:"capabilities,omitempty"`
}

type gatewayAcknowledgement struct {
	Type        string    `json:"type"`
	RequestType string    `json:"request_type"`
	ServerTime  time.Time `json:"server_time"`
}

type gatewayErrorMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

var gatewayUpgrader = websocket.Upgrader{
	ReadBufferSize:  gatewayReadLimit,
	WriteBufferSize: gatewayReadLimit,
	// Gateway agents are native clients and do not need browser Origin access.
	CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == "" },
}

func (h *Handler) deviceWebSocket(w http.ResponseWriter, r *http.Request) {
	item, ok := r.Context().Value(deviceContextKey{}).(device.Device)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	conn, err := gatewayUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	sessionID, err := newPresenceSessionID()
	if err != nil {
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "session initialization failed"), time.Now().Add(gatewayWriteWait))
		_ = conn.Close()
		return
	}
	if err := h.presence.MarkOnline(r.Context(), item.ID, sessionID); err != nil {
		h.logger.Error("mark gateway online", slog.String("device_id", item.ID), slog.String("error", err.Error()))
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "presence unavailable"), time.Now().Add(gatewayWriteWait))
		_ = conn.Close()
		return
	}

	done := make(chan struct{})
	defer func() {
		close(done)
		_ = conn.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := h.presence.MarkOffline(ctx, item.ID, sessionID); err != nil {
			h.logger.Warn("mark gateway offline", slog.String("device_id", item.ID), slog.String("error", err.Error()))
		}
	}()

	conn.SetReadLimit(gatewayReadLimit)
	_ = conn.SetReadDeadline(time.Now().Add(gatewayReadWait))
	conn.SetPongHandler(func(string) error {
		if err := h.presence.TouchPresence(r.Context(), item.ID, sessionID); err != nil {
			return err
		}
		return conn.SetReadDeadline(time.Now().Add(gatewayReadWait))
	})

	go func() {
		ticker := time.NewTicker(gatewayPingEvery)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(gatewayWriteWait)); err != nil {
					_ = conn.Close()
					return
				}
			}
		}
	}()

	for {
		_, payload, readErr := conn.ReadMessage()
		if readErr != nil {
			return
		}
		var message gatewayMessage
		decoder := json.NewDecoder(bytes.NewReader(payload))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&message); err != nil {
			h.writeGatewayError(conn, "invalid message")
			h.closeGateway(conn, websocket.ClosePolicyViolation, "invalid message")
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			h.writeGatewayError(conn, "message must contain one JSON object")
			h.closeGateway(conn, websocket.ClosePolicyViolation, "invalid message")
			return
		}

		switch message.Type {
		case "heartbeat":
			readErr = h.presence.TouchPresence(r.Context(), item.ID, sessionID)
		case "capabilities":
			if message.Capabilities == nil {
				h.writeGatewayError(conn, "capabilities are required")
				h.closeGateway(conn, websocket.ClosePolicyViolation, "invalid capability report")
				return
			}
			readErr = h.presence.UpdateCapabilities(r.Context(), item.ID, sessionID, *message.Capabilities)
		default:
			h.writeGatewayError(conn, "unsupported message type")
			h.closeGateway(conn, websocket.ClosePolicyViolation, "unsupported message type")
			return
		}
		if readErr != nil {
			if errors.Is(readErr, device.ErrPresenceSessionLost) || errors.Is(readErr, device.ErrDeviceRevoked) {
				h.closeGateway(conn, websocket.ClosePolicyViolation, "session no longer active")
				return
			}
			h.logger.Error("process gateway websocket message", slog.String("device_id", item.ID), slog.String("error", readErr.Error()))
			h.writeGatewayError(conn, "presence update failed")
			h.closeGateway(conn, websocket.CloseInternalServerErr, "presence update failed")
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(gatewayReadWait))
		if err := conn.WriteJSON(gatewayAcknowledgement{Type: "ack", RequestType: message.Type, ServerTime: time.Now().UTC()}); err != nil {
			return
		}
	}
}

func (h *Handler) writeGatewayError(conn *websocket.Conn, message string) {
	_ = conn.WriteJSON(gatewayErrorMessage{Type: "error", Message: message})
}

func (h *Handler) closeGateway(conn *websocket.Conn, code int, reason string) {
	_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(gatewayWriteWait))
}

func newPresenceSessionID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(raw)
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}
