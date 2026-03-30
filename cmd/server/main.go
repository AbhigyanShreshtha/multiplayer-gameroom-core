package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"multiplayer-gameroom-core/internal/app"
)

func main() {
	cfg := app.LoadConfig()
	application := app.New(cfg)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("multiplayer gameroom core listening on %s", application.Addr())
	if err := application.Run(ctx); err != nil {
		log.Fatalf("server stopped with error: %v", err)
	}
}
