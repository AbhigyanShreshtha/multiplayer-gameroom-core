package chat

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

var ErrEmptyMessage = errors.New("chat message cannot be empty")

type Service struct {
	mu      sync.RWMutex
	limit   int
	history map[string][]Message
}

func NewService(limit int) *Service {
	if limit <= 0 {
		limit = 100
	}

	return &Service{
		limit:   limit,
		history: make(map[string][]Message),
	}
}

func (s *Service) AddMessage(roomID, playerID, displayName, text string) (Message, error) {
	sanitized := strings.TrimSpace(text)
	if sanitized == "" {
		return Message{}, ErrEmptyMessage
	}

	msg := Message{
		ID:          newMessageID(),
		RoomID:      roomID,
		PlayerID:    playerID,
		DisplayName: strings.TrimSpace(displayName),
		Text:        sanitized,
		Timestamp:   time.Now().Unix(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	roomHistory := append(s.history[roomID], msg)
	if len(roomHistory) > s.limit {
		roomHistory = roomHistory[len(roomHistory)-s.limit:]
	}

	s.history[roomID] = roomHistory
	return msg, nil
}

func (s *Service) History(roomID string) []Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	history := s.history[roomID]
	out := make([]Message, len(history))
	copy(out, history)
	return out
}

func (s *Service) Reset(roomID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.history, roomID)
}

func newMessageID() string {
	const alphaNum = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	raw := make([]byte, 12)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Sprintf("msg_%d", time.Now().UnixNano())
	}

	token := make([]byte, len(raw))
	for i, b := range raw {
		token[i] = alphaNum[int(b)%len(alphaNum)]
	}

	return "msg_" + string(token)
}
