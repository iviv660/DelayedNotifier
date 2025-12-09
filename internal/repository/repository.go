package repository

import (
	"context"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

type NotificationRepository interface {
	Create(ctx context.Context, n model.Notification) (model.Notification, error)
	GetByID(ctx context.Context, id int64) (model.Notification, error)
	Update(ctx context.Context, n model.Notification) error
	MarkSent(ctx context.Context, id int64) error
	MarkCanceled(ctx context.Context, id int64) error
	MarkFailed(ctx context.Context, id int64) error
}
