package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"salestracker/internal/config"
	"salestracker/internal/db"
	"salestracker/internal/httpapi"
	"salestracker/internal/repo"
	"salestracker/internal/service"
	"syscall"
	"time"
)

func main() {
	cfg := config.MustLoadConfig()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	conn := db.MustOpen(ctx, cfg.DatabaseURL)
	defer conn.Close()

	db.MustEnsureSchema(ctx, conn)

	r := repo.New(conn)
	svc := service.New(r)

	app := httpapi.New(svc, cfg.Debug)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("listening on http://localhost:%s", cfg.Port)
		log.Printf("UI: http://localhost:%s/", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http serve: %v", err)
		}
	}()

	<-ctx.Done()
	shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shCtx)
}
