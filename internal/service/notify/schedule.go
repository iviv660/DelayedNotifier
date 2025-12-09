package notify

import (
	"context"

	"github.com/iviv660/DelayedNotifier/internal/model"
	"github.com/iviv660/DelayedNotifier/internal/service"
)

func (s *Service) Schedule(ctx context.Context, in service.CreateNotificationInput) (model.Notification, error) {
	notif, err := s.repo.Create(ctx, model.Notification{
		UserID:   in.UserID,
		Channel:  in.Channel,
		Status:   model.StatusPending,
		SendAt:   in.SendAt,
		Text:     in.Text,
		Attempts: 0,
	})
	if err != nil {
		return model.Notification{}, err
	}

	if err := s.adapter.Enqueue(ctx, notif); err != nil {
		_ = s.repo.MarkFailed(ctx, notif.ID)
		return model.Notification{}, err
	}

	return notif, nil
}
