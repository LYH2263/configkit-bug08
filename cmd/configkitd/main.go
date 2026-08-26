package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/LYH2263/go-configkit"
	"github.com/LYH2263/go-configkit/console"
)

func main() {
	addr := ":8235"
	if v := os.Getenv("CONFIGKITD_ADDR"); v != "" {
		addr = v
	}
	k := configkit.New()
	srv := console.NewServer(k, addr)
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	log.Printf("configkitd listening on %s", addr)
	if err := srv.Start(ctx); err != nil && err != context.Canceled {
		log.Fatalf("server: %v", err)
	}
	_ = k.Close()
}
