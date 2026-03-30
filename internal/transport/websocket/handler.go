package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	cws "github.com/coder/websocket"

	"multiplayer-gameroom-core/internal/core"
	"multiplayer-gameroom-core/pkg/protocol"
)

type Handler struct {
	server    *core.Server
	hub       *Hub
	readLimit int64
	writeWait time.Duration
}

func NewHandler(server *core.Server, hub *Hub, readLimit int64, writeWait time.Duration) *Handler {
	if readLimit <= 0 {
		readLimit = 1 << 20
	}
	if writeWait <= 0 {
		writeWait = 5 * time.Second
	}

	return &Handler{
		server:    server,
		hub:       hub,
		readLimit: readLimit,
		writeWait: writeWait,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := cws.Accept(w, r, &cws.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}

	client := NewClient(conn, r.RemoteAddr)
	client.SetReadLimit(h.readLimit)
	h.hub.Register(client)

	defer func() {
		h.hub.Unregister(client.ID())
		_ = h.server.DisconnectConnection(client.ID())
		_ = client.Close()
	}()

	ctx := r.Context()
	requestedSessionID := strings.TrimSpace(r.URL.Query().Get("sessionId"))
	session, err := h.server.RegisterConnection(ctx, client, requestedSessionID)
	if err != nil {
		_ = writeEnvelope(ctx, client, h.writeWait, protocol.Envelope{
			Type:      protocol.TypeError,
			SessionID: requestedSessionID,
			Timestamp: time.Now().Unix(),
			Payload: protocol.MustMarshalPayload(core.ErrorPayload{
				Code:    core.ErrorCode(err),
				Message: core.ErrorMessage(err),
			}),
		})
		return
	}

	_ = writeEnvelope(ctx, client, h.writeWait, protocol.Envelope{
		Type:      protocol.TypeEvent,
		SessionID: session.ID,
		Timestamp: time.Now().Unix(),
		Payload: protocol.MustMarshalPayload(core.EventPayload{
			Name: "session_ready",
			Data: map[string]any{
				"sessionId":    session.ID,
				"connectionId": client.ID(),
			},
		}),
	})

	for {
		data, err := client.Read(ctx)
		if err != nil {
			if websocketClosed(err) {
				return
			}
			return
		}

		var env protocol.Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			_ = writeEnvelope(ctx, client, h.writeWait, protocol.Envelope{
				Type:      protocol.TypeError,
				SessionID: session.ID,
				Timestamp: time.Now().Unix(),
				Payload: protocol.MustMarshalPayload(core.ErrorPayload{
					Code:    "invalid_json",
					Message: err.Error(),
				}),
			})
			continue
		}

		if env.Timestamp == 0 {
			env.Timestamp = time.Now().Unix()
		}
		env.SessionID = session.ID

		if err := h.server.HandleEnvelope(context.Background(), client, env); err != nil {
			return
		}
	}
}

func writeEnvelope(ctx context.Context, conn core.Conn, timeout time.Duration, env protocol.Envelope) error {
	sendCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	data, err := protocol.MarshalEnvelope(env)
	if err != nil {
		return err
	}

	return conn.Send(sendCtx, data)
}

func websocketClosed(err error) bool {
	return errors.Is(err, context.Canceled) ||
		cws.CloseStatus(err) != -1
}
