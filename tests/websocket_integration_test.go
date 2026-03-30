package tests

import (
	"context"
	"encoding/json"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	cws "github.com/coder/websocket"

	"multiplayer-gameroom-core/internal/chat"
	"multiplayer-gameroom-core/internal/core"
	"multiplayer-gameroom-core/internal/game"
	"multiplayer-gameroom-core/internal/game/noop"
	"multiplayer-gameroom-core/internal/httpapi"
	"multiplayer-gameroom-core/internal/store/memory"
	ws "multiplayer-gameroom-core/internal/transport/websocket"
	"multiplayer-gameroom-core/pkg/protocol"
)

func TestWebSocketHappyPath(t *testing.T) {
	registry := game.NewRegistry()
	registry.Register(noop.New())

	server := core.NewServer(
		core.NewRoomManager(memory.NewRoomStore(), 4),
		core.NewSessionManager(memory.NewSessionStore()),
		chat.NewService(100),
		registry,
		core.NewJSONBroadcaster(),
	)
	router := httpapi.NewRouter(ws.NewHandler(server, ws.NewHub(), 1<<20, 5*time.Second))
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Skipf("websocket integration test skipped: listener unavailable in sandbox: %v", err)
	}

	httpServer := httptest.NewUnstartedServer(router)
	httpServer.Listener = listener
	httpServer.Start()
	defer httpServer.Close()

	wsURL := "ws" + strings.TrimPrefix(httpServer.URL, "http") + "/ws"
	ctx := context.Background()

	conn1, _, err := cws.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial conn1: %v", err)
	}
	defer conn1.Close(cws.StatusNormalClosure, "test complete")

	sessionReady1 := mustReadEnvelope(t, conn1)
	if sessionReady1.Type != protocol.TypeEvent {
		t.Fatalf("expected initial event, got %s", sessionReady1.Type)
	}

	if err := writeEnvelope(t, conn1, protocol.Envelope{
		Type:      protocol.TypeCreateRoom,
		RequestID: "req-create",
		Timestamp: time.Now().Unix(),
		Payload: protocol.MustMarshalPayload(core.CreateRoomPayload{
			DisplayName: "Alice",
			MaxPlayers:  2,
		}),
	}); err != nil {
		t.Fatalf("write create room: %v", err)
	}

	roomJoined1 := mustReadType(t, conn1, protocol.TypeRoomJoined)
	roomState1 := mustReadType(t, conn1, protocol.TypeRoomState)
	if roomJoined1.RoomID == "" || roomState1.RoomID == "" {
		t.Fatal("expected room identifiers in create flow")
	}

	conn2, _, err := cws.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial conn2: %v", err)
	}
	defer conn2.Close(cws.StatusNormalClosure, "test complete")

	_ = mustReadEnvelope(t, conn2)
	if err := writeEnvelope(t, conn2, protocol.Envelope{
		Type:      protocol.TypeJoinRoom,
		RequestID: "req-join",
		Timestamp: time.Now().Unix(),
		Payload: protocol.MustMarshalPayload(core.JoinRoomPayload{
			RoomID:      roomJoined1.RoomID,
			DisplayName: "Bob",
		}),
	}); err != nil {
		t.Fatalf("write join room: %v", err)
	}

	_ = mustReadType(t, conn2, protocol.TypeRoomJoined)
	_ = mustReadType(t, conn2, protocol.TypeRoomState)
	_ = mustReadType(t, conn1, protocol.TypeRoomState)

	if err := writeEnvelope(t, conn2, protocol.Envelope{
		Type:      protocol.TypeChatSend,
		RoomID:    roomJoined1.RoomID,
		RequestID: "req-chat",
		Timestamp: time.Now().Unix(),
		Payload: protocol.MustMarshalPayload(core.ChatSendPayload{
			Text: "hello from bob",
		}),
	}); err != nil {
		t.Fatalf("write chat send: %v", err)
	}

	chatEnv1 := mustReadType(t, conn1, protocol.TypeChat)
	chatEnv2 := mustReadType(t, conn2, protocol.TypeChat)
	if chatEnv1.Type != protocol.TypeChat || chatEnv2.Type != protocol.TypeChat {
		t.Fatal("expected chat messages for both clients")
	}

	if err := writeEnvelope(t, conn1, protocol.Envelope{
		Type:      protocol.TypeGameAction,
		RoomID:    roomJoined1.RoomID,
		RequestID: "req-action",
		Timestamp: time.Now().Unix(),
		Payload: protocol.MustMarshalPayload(core.GameActionPayload{
			ActionType: "roll_dice",
			Data:       json.RawMessage(`{"value":4}`),
		}),
	}); err != nil {
		t.Fatalf("write game action: %v", err)
	}

	_ = mustReadType(t, conn1, protocol.TypeEvent)
	_ = mustReadType(t, conn2, protocol.TypeEvent)
	_ = mustReadType(t, conn1, protocol.TypeRoomState)
	_ = mustReadType(t, conn2, protocol.TypeRoomState)

	if err := writeEnvelope(t, conn1, protocol.Envelope{
		Type:      protocol.TypeSync,
		RoomID:    roomJoined1.RoomID,
		RequestID: "req-sync",
		Timestamp: time.Now().Unix(),
	}); err != nil {
		t.Fatalf("write sync request: %v", err)
	}

	syncEnv := mustReadType(t, conn1, protocol.TypeRoomState)
	if syncEnv.RoomID != roomJoined1.RoomID {
		t.Fatalf("unexpected sync room state room id: %s", syncEnv.RoomID)
	}
}

func mustReadEnvelope(t *testing.T, conn *cws.Conn) protocol.Envelope {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read websocket message: %v", err)
	}

	var env protocol.Envelope
	if err := json.Unmarshal(data, &env); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}

	return env
}

func mustReadType(t *testing.T, conn *cws.Conn, expected protocol.MessageType) protocol.Envelope {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		env := mustReadEnvelope(t, conn)
		if env.Type == expected {
			return env
		}
	}

	t.Fatalf("timed out waiting for message type %s", expected)
	return protocol.Envelope{}
}

func writeEnvelope(t *testing.T, conn *cws.Conn, env protocol.Envelope) error {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data, err := protocol.MarshalEnvelope(env)
	if err != nil {
		return err
	}

	return conn.Write(ctx, cws.MessageText, data)
}
