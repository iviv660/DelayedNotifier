package notify

import (
	"context"
	"errors"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

func (r *Repository) GetByID(ctx context.Context, id int64) (model.Notification, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	v, ok := r.repo[id]
	if !ok {
		return model.Notification{}, errors.New("not found")
	}
	return v, nil
}
