package core

import (
	"fmt"

	"multiplayer-gameroom-core/internal/game"
)

type RoomStore interface {
	Save(room *Room) error
	Get(id string) (*Room, bool)
	List() []*Room
	Delete(id string)
}

type RoomManager struct {
	store             RoomStore
	defaultMaxPlayers int
}

func NewRoomManager(store RoomStore, defaultMaxPlayers int) *RoomManager {
	if defaultMaxPlayers <= 0 {
		defaultMaxPlayers = 4
	}

	return &RoomManager{
		store:             store,
		defaultMaxPlayers: defaultMaxPlayers,
	}
}

func (m *RoomManager) CreateRoom(engine game.Engine, maxPlayers int) (*Room, error) {
	if maxPlayers <= 0 {
		maxPlayers = m.defaultMaxPlayers
	}

	for i := 0; i < 20; i++ {
		roomID := randomToken(6)
		if _, exists := m.store.Get(roomID); exists {
			continue
		}

		room := NewRoom(roomID, engine, maxPlayers)
		if err := m.store.Save(room); err != nil {
			return nil, err
		}

		return room, nil
	}

	return nil, fmt.Errorf("failed to allocate room id")
}

func (m *RoomManager) Get(id string) (*Room, error) {
	room, ok := m.store.Get(id)
	if !ok {
		return nil, ErrRoomNotFound
	}

	return room, nil
}

func (m *RoomManager) List() []*Room {
	return m.store.List()
}

func (m *RoomManager) DeleteIfEmpty(id string) {
	room, ok := m.store.Get(id)
	if !ok {
		return
	}

	if room.PlayerCount() == 0 {
		m.store.Delete(id)
	}
}
