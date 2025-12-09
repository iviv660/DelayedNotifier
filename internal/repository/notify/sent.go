package notify

import (
	"context"
	"errors"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

func (r *Repository) MarkSent(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	n, ok := r.repo[id]
	if !ok {
		return errors.New("not found")
	}

	n.Status = model.StatusSent
	r.repo[id] = n

	return nil
}
