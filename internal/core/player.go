package core

type Player struct {
	ID          string `json:"id"`
	SessionID   string `json:"sessionId"`
	DisplayName string `json:"displayName"`
	JoinedAt    int64  `json:"joinedAt"`
	Connected   bool   `json:"connected"`
}
