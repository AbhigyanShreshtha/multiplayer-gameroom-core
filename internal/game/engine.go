package game

import "context"

type Player struct {
	ID          string `json:"id"`
	SessionID   string `json:"sessionId"`
	DisplayName string `json:"displayName"`
}

type Engine interface {
	Name() string
	Init(players []Player) (State, error)
	HandleAction(ctx context.Context, state State, action Action) (State, []Event, error)
	Snapshot(state State) any
	IsFinished(state State) bool
}
