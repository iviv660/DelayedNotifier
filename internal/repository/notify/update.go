package notify

import (
	"context"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

func (r *Repository) Update(ctx context.Context, n model.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.repo[n.ID] = n
	return nil
}
