// Package model содержит доменные сущности для работы с уведомлениями.
package model

import "time"

// NotificationStatus описывает статус уведомления
type NotificationStatus string

const (
	StatusPending  NotificationStatus = "pending"
	StatusSent     NotificationStatus = "sent"
	StatusFailed   NotificationStatus = "failed"
	StatusCanceled NotificationStatus = "canceled"
)

type Notification struct {
	ID       int64              `json:"id"`
	UserID   int64              `json:"user_id"`
	Channel  string             `json:"channel"`
	SendAt   time.Time          `json:"send_at"`
	Status   NotificationStatus `json:"status"`
	Text     string             `json:"text"`
	Attempts int                `json:"attempts"`
}
