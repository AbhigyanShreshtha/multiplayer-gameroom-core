package core

import (
	"errors"
	"fmt"
)

var (
	ErrRoomNotFound      = errors.New("room not found")
	ErrRoomFull          = errors.New("room is full")
	ErrPlayerNotInRoom   = errors.New("player is not in room")
	ErrSessionNotFound   = errors.New("session not found")
	ErrInvalidPayload    = errors.New("invalid payload")
	ErrUnknownMessage    = errors.New("unknown message type")
	ErrAlreadyInRoom     = errors.New("session is already in another room")
	ErrConnectionMissing = errors.New("connection is not bound to a session")
)

type AppError struct {
	Code    string
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}

	if e.Err != nil {
		return e.Err.Error()
	}

	return "application error"
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func WrapError(code, message string, err error) error {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

func ErrorCode(err error) string {
	var appErr *AppError
	if errors.As(err, &appErr) && appErr.Code != "" {
		return appErr.Code
	}

	switch {
	case errors.Is(err, ErrRoomNotFound):
		return "room_not_found"
	case errors.Is(err, ErrRoomFull):
		return "room_full"
	case errors.Is(err, ErrPlayerNotInRoom):
		return "player_not_in_room"
	case errors.Is(err, ErrSessionNotFound):
		return "session_not_found"
	case errors.Is(err, ErrInvalidPayload):
		return "invalid_payload"
	case errors.Is(err, ErrUnknownMessage):
		return "unknown_message_type"
	case errors.Is(err, ErrAlreadyInRoom):
		return "already_in_room"
	case errors.Is(err, ErrConnectionMissing):
		return "connection_missing"
	default:
		return "internal_error"
	}
}

func ErrorMessage(err error) string {
	if err == nil {
		return ""
	}

	return fmt.Sprintf("%s", err)
}
