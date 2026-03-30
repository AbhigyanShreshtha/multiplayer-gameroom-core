package core

import (
	"context"
	"strings"
	"sync"
	"time"

	"multiplayer-gameroom-core/internal/chat"
	"multiplayer-gameroom-core/internal/game"
)

type RoomStatus string

const (
	RoomStatusWaiting    RoomStatus = "waiting"
	RoomStatusInProgress RoomStatus = "in_progress"
	RoomStatusFinished   RoomStatus = "finished"
)

type Room struct {
	mu              sync.RWMutex
	id              string
	status          RoomStatus
	maxPlayers      int
	engine          game.Engine
	gameState       game.State
	players         map[string]Player
	playerOrder     []string
	sessionToPlayer map[string]string
	connections     map[string]Conn
	connToPlayer    map[string]string
	updatedAt       int64
}

func NewRoom(id string, engine game.Engine, maxPlayers int) *Room {
	if maxPlayers <= 0 {
		maxPlayers = 4
	}

	return &Room{
		id:              id,
		status:          RoomStatusWaiting,
		maxPlayers:      maxPlayers,
		engine:          engine,
		players:         make(map[string]Player),
		sessionToPlayer: make(map[string]string),
		connections:     make(map[string]Conn),
		connToPlayer:    make(map[string]string),
		updatedAt:       time.Now().Unix(),
	}
}

func (r *Room) ID() string {
	return r.id
}

func (r *Room) EngineName() string {
	return r.engine.Name()
}

func (r *Room) Status() RoomStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.status
}

func (r *Room) MaxPlayers() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.maxPlayers
}

func (r *Room) PlayerCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.players)
}

func (r *Room) Join(sessionID, displayName string, conn Conn) (Player, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if playerID, ok := r.sessionToPlayer[sessionID]; ok {
		player := r.players[playerID]
		player.Connected = true
		r.players[playerID] = player
		r.bindConnectionLocked(player.ID, conn)
		r.updatedAt = time.Now().Unix()
		return player, nil
	}

	if len(r.players) >= r.maxPlayers {
		return Player{}, ErrRoomFull
	}

	player := Player{
		ID:          NewID("player"),
		SessionID:   sessionID,
		DisplayName: sanitizeDisplayName(displayName),
		JoinedAt:    time.Now().Unix(),
		Connected:   true,
	}

	r.players[player.ID] = player
	r.playerOrder = append(r.playerOrder, player.ID)
	r.sessionToPlayer[sessionID] = player.ID
	r.bindConnectionLocked(player.ID, conn)
	if err := r.rebuildWaitingStateLocked(); err != nil {
		return Player{}, err
	}
	r.updatedAt = time.Now().Unix()

	return player, nil
}

func (r *Room) Leave(sessionID string) (Player, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	playerID, ok := r.sessionToPlayer[sessionID]
	if !ok {
		return Player{}, ErrPlayerNotInRoom
	}

	player := r.players[playerID]
	delete(r.players, playerID)
	delete(r.sessionToPlayer, sessionID)
	r.playerOrder = removeString(r.playerOrder, playerID)

	for connID, boundPlayerID := range r.connToPlayer {
		if boundPlayerID == playerID {
			delete(r.connections, connID)
			delete(r.connToPlayer, connID)
		}
	}

	if err := r.rebuildWaitingStateLocked(); err != nil {
		return Player{}, err
	}
	r.updatedAt = time.Now().Unix()
	return player, nil
}

func (r *Room) UnbindConnection(connID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	playerID, ok := r.connToPlayer[connID]
	delete(r.connections, connID)
	delete(r.connToPlayer, connID)
	if !ok {
		return
	}

	player := r.players[playerID]
	player.Connected = r.hasActiveConnectionLocked(playerID)
	r.players[playerID] = player
	r.updatedAt = time.Now().Unix()
}

func (r *Room) PlayerBySession(sessionID string) (Player, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	playerID, ok := r.sessionToPlayer[sessionID]
	if !ok {
		return Player{}, false
	}

	player, ok := r.players[playerID]
	return player, ok
}

func (r *Room) HasSession(sessionID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, ok := r.sessionToPlayer[sessionID]
	return ok
}

func (r *Room) Snapshot(chatHistory []chat.Message) RoomSnapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()

	players := make([]Player, 0, len(r.playerOrder))
	for _, playerID := range r.playerOrder {
		player, ok := r.players[playerID]
		if ok {
			players = append(players, player)
		}
	}

	return RoomSnapshot{
		ID:         r.id,
		Game:       r.engine.Name(),
		Status:     r.status,
		MaxPlayers: r.maxPlayers,
		Players:    players,
		Chat:       append([]chat.Message(nil), chatHistory...),
		GameState:  r.engine.Snapshot(r.gameState),
		UpdatedAt:  r.updatedAt,
	}
}

func (r *Room) HandleGameAction(ctx context.Context, action game.Action) ([]game.Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.players[action.PlayerID]; !ok {
		return nil, ErrPlayerNotInRoom
	}

	if r.gameState == nil {
		if err := r.rebuildWaitingStateLocked(); err != nil {
			return nil, err
		}
	}

	state, events, err := r.engine.HandleAction(ctx, r.gameState, action)
	if err != nil {
		return nil, err
	}

	r.gameState = state
	if r.engine.IsFinished(state) {
		r.status = RoomStatusFinished
	} else {
		r.status = RoomStatusInProgress
	}
	r.updatedAt = time.Now().Unix()

	return events, nil
}

func (r *Room) Broadcast(ctx context.Context, msg []byte) error {
	conns := r.connectionSnapshot()
	var lastErr error
	for _, conn := range conns {
		if err := conn.Send(ctx, msg); err != nil {
			lastErr = err
		}
	}

	return lastErr
}

func (r *Room) connectionSnapshot() []Conn {
	r.mu.RLock()
	defer r.mu.RUnlock()

	conns := make([]Conn, 0, len(r.connections))
	for _, conn := range r.connections {
		conns = append(conns, conn)
	}
	return conns
}

func (r *Room) bindConnectionLocked(playerID string, conn Conn) {
	if conn == nil {
		return
	}

	r.connections[conn.ID()] = conn
	r.connToPlayer[conn.ID()] = playerID
}

func (r *Room) hasActiveConnectionLocked(playerID string) bool {
	for _, boundPlayerID := range r.connToPlayer {
		if boundPlayerID == playerID {
			return true
		}
	}

	return false
}

func (r *Room) rebuildWaitingStateLocked() error {
	if r.status != RoomStatusWaiting && len(r.players) > 0 {
		return nil
	}

	if len(r.players) == 0 {
		r.gameState = nil
		r.status = RoomStatusWaiting
		return nil
	}

	players := make([]game.Player, 0, len(r.playerOrder))
	for _, playerID := range r.playerOrder {
		player, ok := r.players[playerID]
		if !ok {
			continue
		}
		players = append(players, game.Player{
			ID:          player.ID,
			SessionID:   player.SessionID,
			DisplayName: player.DisplayName,
		})
	}

	state, err := r.engine.Init(players)
	if err != nil {
		return err
	}

	r.gameState = state
	r.status = RoomStatusWaiting
	return nil
}

func sanitizeDisplayName(name string) string {
	sanitized := strings.TrimSpace(name)
	if sanitized == "" {
		return "Player"
	}

	return sanitized
}

func removeString(values []string, target string) []string {
	filtered := values[:0]
	for _, value := range values {
		if value != target {
			filtered = append(filtered, value)
		}
	}

	out := make([]string, len(filtered))
	copy(out, filtered)
	return out
}
