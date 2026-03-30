package noop

import (
	"context"
	"encoding/json"
	"time"

	"multiplayer-gameroom-core/internal/game"
)

type state struct {
	Engine         string          `json:"engine"`
	PlayerCount    int             `json:"playerCount"`
	ActionCount    int             `json:"actionCount"`
	LastActionType string          `json:"lastActionType,omitempty"`
	LastActorID    string          `json:"lastActorId,omitempty"`
	LastPayload    json.RawMessage `json:"lastPayload,omitempty"`
	UpdatedAt      int64           `json:"updatedAt"`
}

type Engine struct{}

func New() *Engine {
	return &Engine{}
}

func (e *Engine) Name() string {
	return "noop"
}

func (e *Engine) Init(players []game.Player) (game.State, error) {
	return state{
		Engine:      e.Name(),
		PlayerCount: len(players),
		UpdatedAt:   time.Now().Unix(),
	}, nil
}

func (e *Engine) HandleAction(_ context.Context, current game.State, action game.Action) (game.State, []game.Event, error) {
	s := state{
		Engine:    e.Name(),
		UpdatedAt: time.Now().Unix(),
	}

	if existing, ok := current.(state); ok {
		s = existing
		s.UpdatedAt = time.Now().Unix()
	}

	s.ActionCount++
	s.LastActionType = action.Type
	s.LastActorID = action.PlayerID
	s.LastPayload = action.Payload

	event := game.Event{
		Type:      "noop_action_applied",
		RoomID:    action.RoomID,
		PlayerID:  action.PlayerID,
		RequestID: action.RequestID,
		Timestamp: time.Now().Unix(),
		Payload: map[string]any{
			"engine":      e.Name(),
			"actionType":  action.Type,
			"actionCount": s.ActionCount,
		},
	}

	return s, []game.Event{event}, nil
}

func (e *Engine) Snapshot(current game.State) any {
	if current == nil {
		return nil
	}

	return current
}

func (e *Engine) IsFinished(game.State) bool {
	return false
}
