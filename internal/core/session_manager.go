package core

import "time"

type SessionStore interface {
	Save(session Session) error
	Get(id string) (Session, bool)
	GetByConnection(connID string) (Session, bool)
	BindConnection(sessionID, connID string) error
	UnbindConnection(connID string)
}

type SessionManager struct {
	store SessionStore
}

func NewSessionManager(store SessionStore) *SessionManager {
	return &SessionManager{store: store}
}

func (m *SessionManager) CreateOrResume(sessionID string) (Session, error) {
	if sessionID != "" {
		if existing, ok := m.store.Get(sessionID); ok {
			existing.LastSeenAt = time.Now().Unix()
			if err := m.store.Save(existing); err != nil {
				return Session{}, err
			}
			return existing, nil
		}
	}

	session := NewSession(NewID("sess"), time.Now().Unix())
	if err := m.store.Save(session); err != nil {
		return Session{}, err
	}

	return session, nil
}

func (m *SessionManager) BindConnection(sessionID, connID string) (Session, error) {
	session, ok := m.store.Get(sessionID)
	if !ok {
		return Session{}, ErrSessionNotFound
	}

	if err := m.store.BindConnection(sessionID, connID); err != nil {
		return Session{}, err
	}

	session.ConnectionID = connID
	session.LastSeenAt = time.Now().Unix()
	if err := m.store.Save(session); err != nil {
		return Session{}, err
	}

	return session, nil
}

func (m *SessionManager) Get(id string) (Session, bool) {
	return m.store.Get(id)
}

func (m *SessionManager) GetByConnection(connID string) (Session, bool) {
	return m.store.GetByConnection(connID)
}

func (m *SessionManager) AssignRoom(sessionID, roomID, playerID string) (Session, error) {
	session, ok := m.store.Get(sessionID)
	if !ok {
		return Session{}, ErrSessionNotFound
	}

	session.RoomID = roomID
	session.PlayerID = playerID
	session.LastSeenAt = time.Now().Unix()
	if err := m.store.Save(session); err != nil {
		return Session{}, err
	}

	return session, nil
}

func (m *SessionManager) ClearRoom(sessionID string) error {
	session, ok := m.store.Get(sessionID)
	if !ok {
		return ErrSessionNotFound
	}

	session.RoomID = ""
	session.PlayerID = ""
	session.LastSeenAt = time.Now().Unix()
	return m.store.Save(session)
}

func (m *SessionManager) UnbindConnection(connID string) error {
	session, ok := m.store.GetByConnection(connID)
	if ok {
		session.ConnectionID = ""
		session.LastSeenAt = time.Now().Unix()
		if err := m.store.Save(session); err != nil {
			return err
		}
	}

	m.store.UnbindConnection(connID)
	return nil
}
