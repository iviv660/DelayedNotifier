package notify

import (
	"context"
	"errors"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

func (r *Repository) MarkCanceled(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	n, ok := r.repo[id]
	if !ok {
		return errors.New("repository id does not exist")
	}

	n.Status = model.StatusCanceled
	r.repo[id] = n

	return nil
}
