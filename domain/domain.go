package domain

import (
	"errors"
	"time"
)

var ErrHookNotFound = errors.New("hook not found")

type Hook struct {
	ID        string
	CreatedAt time.Time
}

type WebhookRequest struct {
	Method     string
	Path       string
	Headers    map[string]string
	Body       string
	IP         string
	ReceivedAt time.Time
}
