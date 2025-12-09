package notify

import (
	"context"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

func (s *Service) GetStatus(ctx context.Context, id int64) (model.NotificationStatus, error) {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	return n.Status, nil
}
