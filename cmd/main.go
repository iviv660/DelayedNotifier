package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	rabbitNotify "github.com/iviv660/DelayedNotifier/internal/adapter/notify"
	v1 "github.com/iviv660/DelayedNotifier/internal/api/v1"
	notifyworker "github.com/iviv660/DelayedNotifier/internal/notify"
	notifyrepo "github.com/iviv660/DelayedNotifier/internal/repository/notify"
	notifyservice "github.com/iviv660/DelayedNotifier/internal/service/notify"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// --- конфиг из env ---
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@localhost:5672/"
	}

	queueName := os.Getenv("QUEUE_NAME")
	if queueName == "" {
		queueName = "notifications"
	}

	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	repository := notifyrepo.NewRepository()

	queue, err := rabbitNotify.NewQueue(ctx, rabbitURL, queueName)
	if err != nil {
		log.Fatal("init queue:", err)
	}
	defer queue.Close()

	sender := notifyworker.NewLogSender()

	svc := notifyservice.NewService(repository, queue)
	w := notifyworker.NewWorker(queue, repository, sender)

	r := chi.NewRouter()
	api := v1.NewAPI(r, svc)

	srv := &http.Server{
		Addr:    httpAddr,
		Handler: api.Router(),
	}

	log.Printf("starting HTTP server on %s", httpAddr)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Println("http server error:", err)
			cancel()
		}
	}()

	go func() {
		if err := w.Run(ctx); err != nil {
			log.Println("worker error:", err)
			cancel()
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Println("http shutdown error:", err)
	}

	log.Println("stopped")
}
