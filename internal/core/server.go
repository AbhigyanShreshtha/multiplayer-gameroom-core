package core

import (
	"context"
	"encoding/json"

	"multiplayer-gameroom-core/internal/chat"
	"multiplayer-gameroom-core/internal/game"
	"multiplayer-gameroom-core/pkg/protocol"
)

type Conn interface {
	ID() string
	Send(ctx context.Context, msg []byte) error
	Close() error
	RemoteAddr() string
}

type Server struct {
	rooms       *RoomManager
	sessions    *SessionManager
	chat        *chat.Service
	registry    *game.Registry
	broadcaster Broadcaster
}

func NewServer(
	rooms *RoomManager,
	sessions *SessionManager,
	chatService *chat.Service,
	registry *game.Registry,
	broadcaster Broadcaster,
) *Server {
	return &Server{
		rooms:       rooms,
		sessions:    sessions,
		chat:        chatService,
		registry:    registry,
		broadcaster: broadcaster,
	}
}

func (s *Server) SessionByConnection(connID string) (Session, bool) {
	return s.sessions.GetByConnection(connID)
}

func (s *Server) RegisterConnection(ctx context.Context, conn Conn, requestedSessionID string) (Session, error) {
	session, err := s.sessions.CreateOrResume(requestedSessionID)
	if err != nil {
		return Session{}, err
	}

	session, err = s.sessions.BindConnection(session.ID, conn.ID())
	if err != nil {
		return Session{}, err
	}

	if session.RoomID != "" {
		room, err := s.rooms.Get(session.RoomID)
		if err == nil && room.HasSession(session.ID) {
			if _, err := room.Join(session.ID, "", conn); err != nil {
				return Session{}, err
			}
			_ = s.sendRoomState(ctx, conn, room, session)
		}
	}

	return session, nil
}

func (s *Server) DisconnectConnection(connID string) error {
	session, ok := s.sessions.GetByConnection(connID)
	if ok && session.RoomID != "" {
		if room, err := s.rooms.Get(session.RoomID); err == nil {
			room.UnbindConnection(connID)
		}
	}

	return s.sessions.UnbindConnection(connID)
}

func (s *Server) HandleEnvelope(ctx context.Context, conn Conn, env protocol.Envelope) error {
	session, ok := s.sessions.GetByConnection(conn.ID())
	if !ok {
		return s.sendError(ctx, conn, env, ErrConnectionMissing)
	}

	switch env.Type {
	case protocol.TypeCreateRoom:
		return s.handleCreateRoom(ctx, conn, session, env)
	case protocol.TypeJoinRoom:
		return s.handleJoinRoom(ctx, conn, session, env)
	case protocol.TypeLeaveRoom:
		return s.handleLeaveRoom(ctx, conn, session, env)
	case protocol.TypeChatSend:
		return s.handleChatSend(ctx, conn, session, env)
	case protocol.TypeSync:
		return s.handleSync(ctx, conn, session, env)
	case protocol.TypePing:
		return s.broadcaster.Send(ctx, conn, protocol.Envelope{
			Type:      protocol.TypePong,
			RoomID:    session.RoomID,
			SessionID: session.ID,
			PlayerID:  session.PlayerID,
			RequestID: env.RequestID,
			Timestamp: env.Timestamp,
			Payload:   env.Payload,
		})
	case protocol.TypeGameAction:
		return s.handleGameAction(ctx, conn, session, env)
	default:
		return s.sendError(ctx, conn, env, ErrUnknownMessage)
	}
}

func (s *Server) handleCreateRoom(ctx context.Context, conn Conn, session Session, env protocol.Envelope) error {
	payload, err := protocol.DecodePayload[CreateRoomPayload](env)
	if err != nil {
		return s.sendError(ctx, conn, env, WrapError("invalid_payload", "invalid create_room payload", err))
	}

	if session.RoomID != "" {
		return s.sendError(ctx, conn, env, ErrAlreadyInRoom)
	}

	engine, err := s.registry.Get(payload.Game)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	room, err := s.rooms.CreateRoom(engine, payload.MaxPlayers)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	player, err := room.Join(session.ID, payload.DisplayName, conn)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	session, err = s.sessions.AssignRoom(session.ID, room.ID(), player.ID)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	if err := s.broadcaster.Send(ctx, conn, protocol.Envelope{
		Type:      protocol.TypeRoomJoined,
		RoomID:    room.ID(),
		SessionID: session.ID,
		PlayerID:  player.ID,
		RequestID: env.RequestID,
		Timestamp: env.Timestamp,
		Payload: protocol.MustMarshalPayload(RoomJoinedPayload{
			SessionID: session.ID,
			Player:    player,
			Room:      room.Snapshot(s.chat.History(room.ID())),
		}),
	}); err != nil {
		return err
	}

	return s.broadcastRoomState(ctx, room)
}

func (s *Server) handleJoinRoom(ctx context.Context, conn Conn, session Session, env protocol.Envelope) error {
	payload, err := protocol.DecodePayload[JoinRoomPayload](env)
	if err != nil {
		return s.sendError(ctx, conn, env, WrapError("invalid_payload", "invalid join_room payload", err))
	}

	roomID := payload.RoomID
	if roomID == "" {
		roomID = env.RoomID
	}

	if roomID == "" {
		return s.sendError(ctx, conn, env, WrapError("missing_room_id", "roomId is required", ErrInvalidPayload))
	}

	if session.RoomID != "" && session.RoomID != roomID {
		return s.sendError(ctx, conn, env, ErrAlreadyInRoom)
	}

	room, err := s.rooms.Get(roomID)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	player, err := room.Join(session.ID, payload.DisplayName, conn)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	session, err = s.sessions.AssignRoom(session.ID, room.ID(), player.ID)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	if err := s.broadcaster.Send(ctx, conn, protocol.Envelope{
		Type:      protocol.TypeRoomJoined,
		RoomID:    room.ID(),
		SessionID: session.ID,
		PlayerID:  player.ID,
		RequestID: env.RequestID,
		Timestamp: env.Timestamp,
		Payload: protocol.MustMarshalPayload(RoomJoinedPayload{
			SessionID: session.ID,
			Player:    player,
			Room:      room.Snapshot(s.chat.History(room.ID())),
		}),
	}); err != nil {
		return err
	}

	return s.broadcastRoomState(ctx, room)
}

func (s *Server) handleLeaveRoom(ctx context.Context, conn Conn, session Session, env protocol.Envelope) error {
	roomID := session.RoomID
	if roomID == "" {
		return s.sendError(ctx, conn, env, ErrPlayerNotInRoom)
	}

	room, err := s.rooms.Get(roomID)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	player, err := room.Leave(session.ID)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	if err := s.sessions.ClearRoom(session.ID); err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	if err := s.broadcaster.Send(ctx, conn, protocol.Envelope{
		Type:      protocol.TypeRoomLeft,
		RoomID:    roomID,
		SessionID: session.ID,
		PlayerID:  player.ID,
		RequestID: env.RequestID,
		Timestamp: env.Timestamp,
		Payload: protocol.MustMarshalPayload(RoomLeftPayload{
			RoomID:   roomID,
			PlayerID: player.ID,
		}),
	}); err != nil {
		return err
	}

	s.rooms.DeleteIfEmpty(roomID)
	return s.broadcastRoomState(ctx, room)
}

func (s *Server) handleChatSend(ctx context.Context, conn Conn, session Session, env protocol.Envelope) error {
	if session.RoomID == "" {
		return s.sendError(ctx, conn, env, ErrPlayerNotInRoom)
	}

	room, err := s.rooms.Get(session.RoomID)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	player, ok := room.PlayerBySession(session.ID)
	if !ok {
		return s.sendError(ctx, conn, env, ErrPlayerNotInRoom)
	}

	payload, err := protocol.DecodePayload[ChatSendPayload](env)
	if err != nil {
		return s.sendError(ctx, conn, env, WrapError("invalid_payload", "invalid chat payload", err))
	}

	msg, err := s.chat.AddMessage(room.ID(), player.ID, player.DisplayName, payload.Text)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	return s.broadcaster.Broadcast(ctx, room, protocol.Envelope{
		Type:      protocol.TypeChat,
		RoomID:    room.ID(),
		SessionID: session.ID,
		PlayerID:  player.ID,
		RequestID: env.RequestID,
		Timestamp: msg.Timestamp,
		Payload:   protocol.MustMarshalPayload(msg),
	})
}

func (s *Server) handleSync(ctx context.Context, conn Conn, session Session, env protocol.Envelope) error {
	if session.RoomID == "" {
		return s.sendError(ctx, conn, env, ErrPlayerNotInRoom)
	}

	room, err := s.rooms.Get(session.RoomID)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	return s.sendRoomState(ctx, conn, room, session)
}

func (s *Server) handleGameAction(ctx context.Context, conn Conn, session Session, env protocol.Envelope) error {
	if session.RoomID == "" {
		return s.sendError(ctx, conn, env, ErrPlayerNotInRoom)
	}

	room, err := s.rooms.Get(session.RoomID)
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	player, ok := room.PlayerBySession(session.ID)
	if !ok {
		return s.sendError(ctx, conn, env, ErrPlayerNotInRoom)
	}

	payload, err := protocol.DecodePayload[GameActionPayload](env)
	if err != nil {
		return s.sendError(ctx, conn, env, WrapError("invalid_payload", "invalid game_action payload", err))
	}

	events, err := room.HandleGameAction(ctx, game.Action{
		Type:      payload.ActionType,
		RoomID:    room.ID(),
		PlayerID:  player.ID,
		RequestID: env.RequestID,
		Timestamp: env.Timestamp,
		Payload:   json.RawMessage(payload.Data),
	})
	if err != nil {
		return s.sendError(ctx, conn, env, err)
	}

	for _, event := range events {
		if err := s.broadcaster.Broadcast(ctx, room, protocol.Envelope{
			Type:      protocol.TypeEvent,
			RoomID:    room.ID(),
			SessionID: session.ID,
			PlayerID:  player.ID,
			RequestID: env.RequestID,
			Timestamp: event.Timestamp,
			Payload:   protocol.MustMarshalPayload(event),
		}); err != nil {
			return err
		}
	}

	return s.broadcastRoomState(ctx, room)
}

func (s *Server) broadcastRoomState(ctx context.Context, room *Room) error {
	return s.broadcaster.Broadcast(ctx, room, protocol.Envelope{
		Type:      protocol.TypeRoomState,
		RoomID:    room.ID(),
		Timestamp: room.Snapshot(nil).UpdatedAt,
		Payload:   protocol.MustMarshalPayload(room.Snapshot(s.chat.History(room.ID()))),
	})
}

func (s *Server) sendRoomState(ctx context.Context, conn Conn, room *Room, session Session) error {
	return s.broadcaster.Send(ctx, conn, protocol.Envelope{
		Type:      protocol.TypeRoomState,
		RoomID:    room.ID(),
		SessionID: session.ID,
		PlayerID:  session.PlayerID,
		Timestamp: room.Snapshot(nil).UpdatedAt,
		Payload:   protocol.MustMarshalPayload(room.Snapshot(s.chat.History(room.ID()))),
	})
}

func (s *Server) sendError(ctx context.Context, conn Conn, env protocol.Envelope, err error) error {
	sendErr := s.broadcaster.Send(ctx, conn, protocol.Envelope{
		Type:      protocol.TypeError,
		RoomID:    env.RoomID,
		SessionID: env.SessionID,
		PlayerID:  env.PlayerID,
		RequestID: env.RequestID,
		Timestamp: env.Timestamp,
		Payload: protocol.MustMarshalPayload(ErrorPayload{
			Code:    ErrorCode(err),
			Message: ErrorMessage(err),
		}),
	})
	if sendErr != nil {
		return sendErr
	}

	return nil
}
