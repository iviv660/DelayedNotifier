package service

import (
	"context"
	"time"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

type CreateNotificationInput struct {
	UserID  int64     `json:"user_id"`
	Channel string    `json:"channel"`
	Text    string    `json:"text"`
	SendAt  time.Time `json:"send_at"`
}

type NotificationService interface {
	Schedule(ctx context.Context, in CreateNotificationInput) (model.Notification, error)

	GetStatus(ctx context.Context, id int64) (model.NotificationStatus, error)

	Cancel(ctx context.Context, id int64) error
}
