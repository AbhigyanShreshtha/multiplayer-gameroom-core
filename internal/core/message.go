package core

import (
	"encoding/json"

	"multiplayer-gameroom-core/internal/chat"
)

type CreateRoomPayload struct {
	Game        string `json:"game,omitempty"`
	MaxPlayers  int    `json:"maxPlayers,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

type JoinRoomPayload struct {
	RoomID      string `json:"roomId,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

type LeaveRoomPayload struct {
	RoomID string `json:"roomId,omitempty"`
}

type ChatSendPayload struct {
	Text string `json:"text"`
}

type GameActionPayload struct {
	ActionType string          `json:"actionType"`
	Data       json.RawMessage `json:"data,omitempty"`
}

type RoomJoinedPayload struct {
	SessionID string       `json:"sessionId"`
	Player    Player       `json:"player"`
	Room      RoomSnapshot `json:"room"`
}

type RoomLeftPayload struct {
	RoomID   string `json:"roomId"`
	PlayerID string `json:"playerId"`
}

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type EventPayload struct {
	Name string `json:"name"`
	Data any    `json:"data,omitempty"`
}

type RoomSnapshot struct {
	ID         string         `json:"id"`
	Game       string         `json:"game"`
	Status     RoomStatus     `json:"status"`
	MaxPlayers int            `json:"maxPlayers"`
	Players    []Player       `json:"players"`
	Chat       []chat.Message `json:"chat"`
	GameState  any            `json:"gameState"`
	UpdatedAt  int64          `json:"updatedAt"`
}
