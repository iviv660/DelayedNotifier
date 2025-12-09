package notify

import (
	"context"
	"log"

	"github.com/iviv660/DelayedNotifier/internal/model"
)

type logSender struct{}

func NewLogSender() Sender {
	return &logSender{}
}

func (s *logSender) Send(ctx context.Context, n model.Notification) error {
	log.Printf(
		"send notification: id=%d user_id=%d channel=%s text=%q\n",
		n.ID, n.UserID, n.Channel, n.Text,
	)
	return nil
}
