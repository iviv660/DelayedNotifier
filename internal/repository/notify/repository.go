package notify

import (
	"sync"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

type Repository struct {
	mu   sync.Mutex
	repo map[int64]model.Notification
	id   int64
}

func NewRepository() *Repository {
	return &Repository{
		repo: make(map[int64]model.Notification),
		id:   0,
	}
}
