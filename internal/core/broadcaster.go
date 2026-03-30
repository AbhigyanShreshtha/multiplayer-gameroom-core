package core

import (
	"context"

	"multiplayer-gameroom-core/pkg/protocol"
)

type Broadcaster interface {
	Broadcast(ctx context.Context, room *Room, env protocol.Envelope) error
	Send(ctx context.Context, conn Conn, env protocol.Envelope) error
}

type JSONBroadcaster struct{}

func NewJSONBroadcaster() *JSONBroadcaster {
	return &JSONBroadcaster{}
}

func (b *JSONBroadcaster) Broadcast(ctx context.Context, room *Room, env protocol.Envelope) error {
	data, err := protocol.MarshalEnvelope(env)
	if err != nil {
		return err
	}

	return room.Broadcast(ctx, data)
}

func (b *JSONBroadcaster) Send(ctx context.Context, conn Conn, env protocol.Envelope) error {
	data, err := protocol.MarshalEnvelope(env)
	if err != nil {
		return err
	}

	return conn.Send(ctx, data)
}
