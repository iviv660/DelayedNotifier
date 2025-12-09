package notify

import (
	"context"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

func (r *Repository) Create(ctx context.Context, n model.Notification) (model.Notification, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.id++
	n.ID = r.id

	r.repo[n.ID] = n

	return n, nil
}
