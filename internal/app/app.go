package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"multiplayer-gameroom-core/internal/chat"
	"multiplayer-gameroom-core/internal/core"
	"multiplayer-gameroom-core/internal/game"
	"multiplayer-gameroom-core/internal/game/noop"
	"multiplayer-gameroom-core/internal/httpapi"
	"multiplayer-gameroom-core/internal/store/memory"
	ws "multiplayer-gameroom-core/internal/transport/websocket"
)

type App struct {
	config     Config
	httpServer *http.Server
}

func New(config Config) *App {
	registry := game.NewRegistry()
	registry.Register(noop.New())

	roomStore := memory.NewRoomStore()
	sessionStore := memory.NewSessionStore()
	chatService := chat.NewService(config.ChatHistoryLimit)
	roomManager := core.NewRoomManager(roomStore, config.DefaultRoomSize)
	sessionManager := core.NewSessionManager(sessionStore)
	broadcaster := core.NewJSONBroadcaster()
	server := core.NewServer(roomManager, sessionManager, chatService, registry, broadcaster)
	hub := ws.NewHub()
	wsHandler := ws.NewHandler(server, hub, config.WebSocketReadLimit, config.WriteTimeout)

	return &App{
		config: config,
		httpServer: &http.Server{
			Addr:              config.Address(),
			Handler:           httpapi.NewRouter(wsHandler),
			ReadHeaderTimeout: 5 * time.Second,
		},
	}
}

func (a *App) Run(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = a.httpServer.Shutdown(shutdownCtx)
	}()

	if err := a.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (a *App) Addr() string {
	return a.config.Address()
}
