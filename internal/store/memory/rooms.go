package memory

import (
	"sync"

	"multiplayer-gameroom-core/internal/core"
)

type RoomStore struct {
	mu    sync.RWMutex
	rooms map[string]*core.Room
}

func NewRoomStore() *RoomStore {
	return &RoomStore{
		rooms: make(map[string]*core.Room),
	}
}

func (s *RoomStore) Save(room *core.Room) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.rooms[room.ID()] = room
	return nil
}

func (s *RoomStore) Get(id string) (*core.Room, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	room, ok := s.rooms[id]
	return room, ok
}

func (s *RoomStore) List() []*core.Room {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rooms := make([]*core.Room, 0, len(s.rooms))
	for _, room := range s.rooms {
		rooms = append(rooms, room)
	}

	return rooms
}

func (s *RoomStore) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.rooms, id)
}
