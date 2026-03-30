package tests

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"multiplayer-gameroom-core/internal/chat"
	"multiplayer-gameroom-core/internal/core"
	"multiplayer-gameroom-core/internal/game"
	"multiplayer-gameroom-core/internal/game/noop"
	"multiplayer-gameroom-core/internal/store/memory"
	"multiplayer-gameroom-core/pkg/protocol"
)

type fakeConn struct {
	id         string
	remoteAddr string
	mu         sync.Mutex
	messages   [][]byte
}

func newFakeConn(id string) *fakeConn {
	return &fakeConn{
		id:         id,
		remoteAddr: "127.0.0.1:0",
	}
}

func (c *fakeConn) ID() string { return c.id }

func (c *fakeConn) Send(_ context.Context, msg []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	copied := make([]byte, len(msg))
	copy(copied, msg)
	c.messages = append(c.messages, copied)
	return nil
}

func (c *fakeConn) Close() error { return nil }

func (c *fakeConn) RemoteAddr() string { return c.remoteAddr }

func (c *fakeConn) Envelopes(t *testing.T) []protocol.Envelope {
	t.Helper()

	c.mu.Lock()
	defer c.mu.Unlock()

	out := make([]protocol.Envelope, 0, len(c.messages))
	for _, raw := range c.messages {
		var env protocol.Envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatalf("unmarshal envelope: %v", err)
		}
		out = append(out, env)
	}
	return out
}

func newTestServer() *core.Server {
	registry := game.NewRegistry()
	registry.Register(noop.New())

	return core.NewServer(
		core.NewRoomManager(memory.NewRoomStore(), 4),
		core.NewSessionManager(memory.NewSessionStore()),
		chat.NewService(100),
		registry,
		core.NewJSONBroadcaster(),
	)
}

func TestRoomCreation(t *testing.T) {
	manager := core.NewRoomManager(memory.NewRoomStore(), 4)
	room, err := manager.CreateRoom(noop.New(), 2)
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	if room.ID() == "" {
		t.Fatal("expected room ID to be populated")
	}

	if room.PlayerCount() != 0 {
		t.Fatalf("expected empty room, got %d players", room.PlayerCount())
	}

	if room.MaxPlayers() != 2 {
		t.Fatalf("expected max players 2, got %d", room.MaxPlayers())
	}
}

func TestJoinLeaveBehavior(t *testing.T) {
	room := core.NewRoom("ROOM01", noop.New(), 2)
	conn := newFakeConn("conn-1")

	player, err := room.Join("session-1", "Alice", conn)
	if err != nil {
		t.Fatalf("join room: %v", err)
	}

	if player.DisplayName != "Alice" {
		t.Fatalf("unexpected display name: %s", player.DisplayName)
	}

	if room.PlayerCount() != 1 {
		t.Fatalf("expected player count 1, got %d", room.PlayerCount())
	}

	leftPlayer, err := room.Leave("session-1")
	if err != nil {
		t.Fatalf("leave room: %v", err)
	}

	if leftPlayer.ID != player.ID {
		t.Fatalf("expected same player to leave, got %s want %s", leftPlayer.ID, player.ID)
	}

	if room.PlayerCount() != 0 {
		t.Fatalf("expected empty room after leave, got %d", room.PlayerCount())
	}
}

func TestMaxRoomSizeEnforcement(t *testing.T) {
	room := core.NewRoom("ROOM01", noop.New(), 1)

	if _, err := room.Join("session-1", "Alice", newFakeConn("conn-1")); err != nil {
		t.Fatalf("first join failed: %v", err)
	}

	if _, err := room.Join("session-2", "Bob", newFakeConn("conn-2")); !errors.Is(err, core.ErrRoomFull) {
		t.Fatalf("expected ErrRoomFull, got %v", err)
	}
}

func TestChatHistoryBounds(t *testing.T) {
	service := chat.NewService(3)

	for _, text := range []string{"one", "two", "three", "four"} {
		if _, err := service.AddMessage("ROOM01", "player-1", "Alice", text); err != nil {
			t.Fatalf("add chat message: %v", err)
		}
	}

	history := service.History("ROOM01")
	if len(history) != 3 {
		t.Fatalf("expected 3 messages, got %d", len(history))
	}

	if history[0].Text != "two" || history[2].Text != "four" {
		t.Fatalf("unexpected bounded history: %#v", history)
	}
}

func TestSnapshotGeneration(t *testing.T) {
	room := core.NewRoom("ROOM01", noop.New(), 2)
	player, err := room.Join("session-1", "Alice", newFakeConn("conn-1"))
	if err != nil {
		t.Fatalf("join room: %v", err)
	}

	chatHistory := []chat.Message{
		{ID: "msg-1", RoomID: "ROOM01", PlayerID: player.ID, DisplayName: player.DisplayName, Text: "hello", Timestamp: time.Now().Unix()},
	}
	snapshot := room.Snapshot(chatHistory)

	if snapshot.ID != "ROOM01" {
		t.Fatalf("unexpected snapshot room id: %s", snapshot.ID)
	}

	if len(snapshot.Players) != 1 {
		t.Fatalf("expected 1 player in snapshot, got %d", len(snapshot.Players))
	}

	if len(snapshot.Chat) != 1 {
		t.Fatalf("expected chat history in snapshot, got %d", len(snapshot.Chat))
	}

	if snapshot.GameState == nil {
		t.Fatal("expected game snapshot to be initialized")
	}
}

func TestNoopEngineActionRouting(t *testing.T) {
	server := newTestServer()
	conn := newFakeConn("conn-1")
	ctx := context.Background()

	session, err := server.RegisterConnection(ctx, conn, "")
	if err != nil {
		t.Fatalf("register connection: %v", err)
	}

	createEnv := protocol.Envelope{
		Type:      protocol.TypeCreateRoom,
		SessionID: session.ID,
		RequestID: "req-create",
		Timestamp: time.Now().Unix(),
		Payload: protocol.MustMarshalPayload(core.CreateRoomPayload{
			DisplayName: "Alice",
			MaxPlayers:  2,
		}),
	}
	if err := server.HandleEnvelope(ctx, conn, createEnv); err != nil {
		t.Fatalf("handle create room: %v", err)
	}

	session, ok := serverSessionByConn(t, server, conn.ID())
	if !ok {
		t.Fatal("expected session bound to connection")
	}

	actionEnv := protocol.Envelope{
		Type:      protocol.TypeGameAction,
		RoomID:    session.RoomID,
		SessionID: session.ID,
		PlayerID:  session.PlayerID,
		RequestID: "req-action",
		Timestamp: time.Now().Unix(),
		Payload: protocol.MustMarshalPayload(core.GameActionPayload{
			ActionType: "roll_dice",
			Data:       json.RawMessage(`{"value":6}`),
		}),
	}
	if err := server.HandleEnvelope(ctx, conn, actionEnv); err != nil {
		t.Fatalf("handle game action: %v", err)
	}

	envelopes := conn.Envelopes(t)
	var sawEvent bool
	for _, env := range envelopes {
		if env.Type == protocol.TypeEvent {
			sawEvent = true
			break
		}
	}

	if !sawEvent {
		t.Fatalf("expected noop engine event in envelopes: %#v", envelopes)
	}
}

func TestSessionManagerBehavior(t *testing.T) {
	manager := core.NewSessionManager(memory.NewSessionStore())

	session, err := manager.CreateOrResume("")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	if session.ID == "" {
		t.Fatal("expected session ID")
	}

	session, err = manager.BindConnection(session.ID, "conn-1")
	if err != nil {
		t.Fatalf("bind connection: %v", err)
	}

	lookup, ok := manager.GetByConnection("conn-1")
	if !ok {
		t.Fatal("expected lookup by connection to succeed")
	}

	if lookup.ID != session.ID {
		t.Fatalf("unexpected session lookup: got %s want %s", lookup.ID, session.ID)
	}

	session, err = manager.AssignRoom(session.ID, "ROOM01", "player-1")
	if err != nil {
		t.Fatalf("assign room: %v", err)
	}

	if session.RoomID != "ROOM01" || session.PlayerID != "player-1" {
		t.Fatalf("unexpected room assignment: %#v", session)
	}

	if err := manager.ClearRoom(session.ID); err != nil {
		t.Fatalf("clear room: %v", err)
	}

	session, ok = manager.Get(session.ID)
	if !ok {
		t.Fatal("expected session after clear room")
	}
	if session.RoomID != "" || session.PlayerID != "" {
		t.Fatalf("expected room cleared, got %#v", session)
	}

	if err := manager.UnbindConnection("conn-1"); err != nil {
		t.Fatalf("unbind connection: %v", err)
	}

	if _, ok := manager.GetByConnection("conn-1"); ok {
		t.Fatal("expected connection binding to be removed")
	}
}

func serverSessionByConn(t *testing.T, server *core.Server, connID string) (core.Session, bool) {
	t.Helper()

	return server.SessionByConnection(connID)
}
