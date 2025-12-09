package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

func (q *Queue) Dequeue(ctx context.Context) (model.Notification, error) {
	var empty model.Notification

	select {
	case <-ctx.Done():
		return empty, ctx.Err()

	case msg, ok := <-q.msgs:
		if !ok {
			return empty, errors.New("rabbit dequeue: channel closed")
		}

		defer msg.Ack(false)

		var n model.Notification
		if err := json.Unmarshal(msg.Body, &n); err != nil {
			_ = msg.Nack(false, false)
			return empty, fmt.Errorf("rabbit dequeue: unmarshal: %w", err)
		}

		return n, nil
	}
}
