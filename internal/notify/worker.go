package notify

import (
	"context"
	"time"

	"github.com/iviv660/DelayedNotifier/internal/adapter"
	"github.com/iviv660/DelayedNotifier/internal/model"
	"github.com/iviv660/DelayedNotifier/internal/repository"
)

const (
	maxAttempts    = 5
	initialBackoff = time.Second
	maxBackoff     = 30 * time.Second
)

type Sender interface {
	Send(ctx context.Context, n model.Notification) error
}
type Worker struct {
	queue  adapter.NotifierQueue
	repo   repository.NotificationRepository
	sender Sender
}

func NewWorker(queue adapter.NotifierQueue, repo repository.NotificationRepository, sender Sender) *Worker {
	return &Worker{
		queue:  queue,
		repo:   repo,
		sender: sender,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, err := w.queue.Dequeue(ctx)
		if err != nil {
			time.Sleep(200 * time.Millisecond)
			continue
		}

		w.handleNotification(ctx, n)
	}
}

func (w *Worker) handleNotification(ctx context.Context, n model.Notification) {
	n.Attempts++

	if err := w.sender.Send(ctx, n); err == nil {

		n.Status = model.StatusSent
		_ = w.repo.Update(ctx, n)
		return
	}

	if n.Attempts >= maxAttempts {
		n.Status = model.StatusFailed
		_ = w.repo.Update(ctx, n)
		return
	}

	delay := initialBackoff * time.Duration(1<<(n.Attempts-1))
	if delay > maxBackoff {
		delay = maxBackoff
	}

	n.Status = model.StatusPending
	n.SendAt = time.Now().Add(delay)
	_ = w.repo.Update(ctx, n)

	_ = w.queue.Enqueue(ctx, n)
}
