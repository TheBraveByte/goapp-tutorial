package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/TheBraveByte/goapp-tutorial/driver"
	"github.com/TheBraveByte/goapp-tutorial/handlers"
	"github.com/TheBraveByte/goapp-tutorial/modules/auth"
	"github.com/TheBraveByte/goapp-tutorial/modules/config"
	"github.com/TheBraveByte/goapp-tutorial/modules/database/query"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	client, err := driver.Connection(ctx, cfg.MongoURI)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, client.Disconnect(context.Background())) }()

	db, err := query.NewGoAppDB(ctx, client.Database("go_app"))
	if err != nil {
		return err
	}

	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		return err
	}
	Routes(router, handlers.NewGoApp(db, auth.NewTokens(cfg.Key)))

	return serve(ctx, &http.Server{
		Addr:              cfg.Addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       time.Minute,
	})
}

// serve runs until the context ends, then gives open requests 10 seconds to finish.
func serve(ctx context.Context, server *http.Server) error {
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}
