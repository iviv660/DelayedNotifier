// Package adapter содержит реализацию адаптеров для работы с внешними очередями и сервисами.
package adapter

import (
	"context"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

// NotifierQueue описывает очередь для отправки уведомлений.
type NotifierQueue interface {
	Enqueue(ctx context.Context, n model.Notification) error
	Dequeue(ctx context.Context) (model.Notification, error)
}
