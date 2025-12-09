package notify

import (
	"github.com/iviv660/DelayedNotifier/internal/adapter"
	"github.com/iviv660/DelayedNotifier/internal/repository"
)

type Service struct {
	repo    repository.NotificationRepository
	adapter adapter.NotifierQueue
}

func NewService(repo repository.NotificationRepository, adapter adapter.NotifierQueue) *Service {
	return &Service{
		repo:    repo,
		adapter: adapter,
	}
}
