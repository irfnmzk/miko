package server

import (
	"context"
	"time"

	"github.com/coder/websocket"
)

const (
	defaultKeepAliveEvery   = 30 * time.Second
	defaultKeepAliveTimeout = 10 * time.Second
)

func (hub *Hub) keepAlive(ctx context.Context, cancel context.CancelFunc, socket *websocket.Conn) {
	defer cancel()
	ticker := time.NewTicker(hub.keepAliveEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := hub.ping(ctx, socket); err != nil {
				return
			}
		}
	}
}

func (hub *Hub) ping(ctx context.Context, socket *websocket.Conn) error {
	ctx, cancel := context.WithTimeout(ctx, hub.keepAliveTimeout)
	defer cancel()
	return socket.Ping(ctx)
}
