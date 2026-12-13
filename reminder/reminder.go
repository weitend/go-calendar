package reminder

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrEmptyMessage = errors.New("message is empty")

type Reminder struct {
	Message  string
	Duration time.Duration
	Sent     bool
	timer    *time.Timer
	notifier func(msg string)
}

func NewReminder(message string, d time.Duration, notifier func(msg string)) (*Reminder, error) {
	if len(strings.TrimSpace(message)) == 0 {
		return nil, fmt.Errorf("cant create reminder: %w", ErrEmptyMessage)
	}

	return &Reminder{
		Message:  message,
		Duration: d,
		Sent:     false,
		notifier: notifier,
	}, nil
}

func (r *Reminder) Send() {
	if r.Sent {
		return
	}

	r.notifier(r.Message)
	r.Sent = true
}

func (r *Reminder) Start() {
	r.timer = time.AfterFunc(r.Duration, r.Send)
}

func (r *Reminder) Stop() {
	r.timer.Stop()
}
