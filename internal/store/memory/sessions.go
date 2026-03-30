package memory

import (
	"sync"

	"multiplayer-gameroom-core/internal/core"
)

type SessionStore struct {
	mu            sync.RWMutex
	sessions      map[string]core.Session
	connToSession map[string]string
}

func NewSessionStore() *SessionStore {
	return &SessionStore{
		sessions:      make(map[string]core.Session),
		connToSession: make(map[string]string),
	}
}

func (s *SessionStore) Save(session core.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.sessions[session.ID] = session
	if session.ConnectionID != "" {
		s.connToSession[session.ConnectionID] = session.ID
	}
	return nil
}

func (s *SessionStore) Get(id string) (core.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.sessions[id]
	return session, ok
}

func (s *SessionStore) GetByConnection(connID string) (core.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	sessionID, ok := s.connToSession[connID]
	if !ok {
		return core.Session{}, false
	}

	session, ok := s.sessions[sessionID]
	return session, ok
}

func (s *SessionStore) BindConnection(sessionID, connID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session, ok := s.sessions[sessionID]
	if !ok {
		return core.ErrSessionNotFound
	}

	if session.ConnectionID != "" && session.ConnectionID != connID {
		delete(s.connToSession, session.ConnectionID)
	}

	session.ConnectionID = connID
	s.sessions[sessionID] = session
	s.connToSession[connID] = sessionID
	return nil
}

func (s *SessionStore) UnbindConnection(connID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sessionID, ok := s.connToSession[connID]
	delete(s.connToSession, connID)
	if !ok {
		return
	}

	session, ok := s.sessions[sessionID]
	if !ok {
		return
	}

	if session.ConnectionID == connID {
		session.ConnectionID = ""
		s.sessions[sessionID] = session
	}
}
