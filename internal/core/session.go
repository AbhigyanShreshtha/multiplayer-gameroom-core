package core

type Session struct {
	ID           string `json:"id"`
	ConnectionID string `json:"connectionId,omitempty"`
	RoomID       string `json:"roomId,omitempty"`
	PlayerID     string `json:"playerId,omitempty"`
	CreatedAt    int64  `json:"createdAt"`
	LastSeenAt   int64  `json:"lastSeenAt"`
}

func NewSession(id string, now int64) Session {
	return Session{
		ID:         id,
		CreatedAt:  now,
		LastSeenAt: now,
	}
}
