package protocol

import (
	"encoding/json"
	"time"
)

type MessageType string

const (
	TypeCreateRoom MessageType = "create_room"
	TypeJoinRoom   MessageType = "join_room"
	TypeLeaveRoom  MessageType = "leave_room"
	TypeChatSend   MessageType = "chat_send"
	TypeSync       MessageType = "sync_request"
	TypePing       MessageType = "ping"
	TypeGameAction MessageType = "game_action"

	TypeRoomJoined MessageType = "room_joined"
	TypeRoomLeft   MessageType = "room_left"
	TypeRoomState  MessageType = "room_state"
	TypeChat       MessageType = "chat_message"
	TypeError      MessageType = "error"
	TypePong       MessageType = "pong"
	TypeEvent      MessageType = "event"
)

type Envelope struct {
	Type      MessageType     `json:"type"`
	RoomID    string          `json:"roomId,omitempty"`
	SessionID string          `json:"sessionId,omitempty"`
	PlayerID  string          `json:"playerId,omitempty"`
	RequestID string          `json:"requestId,omitempty"`
	Timestamp int64           `json:"timestamp"`
	Payload   json.RawMessage `json:"payload,omitempty"`
}

func NewEnvelope(messageType MessageType) Envelope {
	return Envelope{
		Type:      messageType,
		Timestamp: time.Now().Unix(),
	}
}

func MarshalEnvelope(env Envelope) ([]byte, error) {
	if env.Timestamp == 0 {
		env.Timestamp = time.Now().Unix()
	}

	return json.Marshal(env)
}

func MustMarshalPayload(v any) json.RawMessage {
	if v == nil {
		return nil
	}

	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}

	return data
}

func DecodePayload[T any](env Envelope) (T, error) {
	var out T
	if len(env.Payload) == 0 {
		return out, nil
	}

	err := json.Unmarshal(env.Payload, &out)
	return out, err
}
