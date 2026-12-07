package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"task-catalog-api/internal/events"
	"task-catalog-api/internal/handler"
	"task-catalog-api/internal/kafka"
	"task-catalog-api/internal/repository"
	"task-catalog-api/internal/retry"
	"task-catalog-api/internal/service"
	"task-catalog-api/migrations"
	"time"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	db, err := sql.Open("postgres", env("DATABASE_URL", "postgres://postgres:postgres@localhost:5433/task_catalog?sslmode=disable"))
	if err != nil {
		return err
	}
	defer db.Close()
	start, stop := context.WithTimeout(ctx, 30*time.Second)
	defer stop()
	if err = db.PingContext(start); err != nil {
		return err
	}
	if err = migrations.Apply(start, db); err != nil {
		return err
	}
	stop()
	broker := kafka.New(env("KAFKA_REST_URL", "http://127.0.0.1:8082"))
	stats := events.NewStats()
	repo := repository.NewPostgresRepository(db)
	svc := service.NewService(repo, repo, repo, service.WithPublisher(broker), service.WithRetryPolicy(retry.Policy{Attempts: 3, Delay: 200 * time.Millisecond, Temporary: kafka.Temporary}))
	mux := http.NewServeMux()
	mux.Handle("/", handler.NewHandler(svc).Routes())
	mux.HandleFunc("GET /events/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(stats.Snapshot())
	})
	// The first-semester graceful shutdown is retained; no new shutdown subsystem.
	consumerDone := make(chan struct{})
	go func() {
		defer close(consumerDone)
		if err := broker.RunConsumer(ctx, stats); err != nil && ctx.Err() == nil {
			log.Printf("Kafka consumer stopped: %v", err)
		}
	}()
	server := &http.Server{Addr: env("HTTP_ADDR", "127.0.0.1:8080"), Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	errCh := make(chan error, 1)
	go func() { log.Printf("API http://%s", server.Addr); errCh <- server.ListenAndServe() }()
	var runErr error
	select {
	case <-ctx.Done():
	case e := <-errCh:
		if !errors.Is(e, http.ErrServerClosed) {
			runErr = e
		}
	}
	cancel()
	shutdown, done := context.WithTimeout(context.Background(), 25*time.Second)
	defer done()
	if err := server.Shutdown(shutdown); err != nil {
		server.Close()
		if runErr == nil {
			runErr = err
		}
	}
	<-consumerDone
	return runErr
}
