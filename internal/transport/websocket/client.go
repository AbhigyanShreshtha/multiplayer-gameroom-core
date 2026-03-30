package websocket

import (
	"context"
	"sync"

	cws "github.com/coder/websocket"

	"multiplayer-gameroom-core/internal/core"
)

var _ core.Conn = (*Client)(nil)

type Client struct {
	id         string
	conn       *cws.Conn
	remoteAddr string
	writeMu    sync.Mutex
	closeOnce  sync.Once
}

func NewClient(conn *cws.Conn, remoteAddr string) *Client {
	return &Client{
		id:         core.NewID("conn"),
		conn:       conn,
		remoteAddr: remoteAddr,
	}
}

func (c *Client) ID() string {
	return c.id
}

func (c *Client) RemoteAddr() string {
	return c.remoteAddr
}

func (c *Client) Read(ctx context.Context) ([]byte, error) {
	_, data, err := c.conn.Read(ctx)
	return data, err
}

func (c *Client) Send(ctx context.Context, msg []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	return c.conn.Write(ctx, cws.MessageText, msg)
}

func (c *Client) Close() error {
	var err error
	c.closeOnce.Do(func() {
		err = c.conn.Close(cws.StatusNormalClosure, "closing")
	})
	return err
}

func (c *Client) SetReadLimit(limit int64) {
	c.conn.SetReadLimit(limit)
}
