package events

import (
	"errors"
	"time"

	"github.com/weitend/go-calendar/reminder"
)

var ErrNegativeDuration = errors.New("reminder duration can't be negative")

func (e *Event) AddReminder(message string, d time.Duration, notifier func(msg string)) error {
	if d < 0 {
		return ErrNegativeDuration
	}

	r, err := reminder.NewReminder(message, d, notifier)
	if err != nil {
		return err
	}

	e.Reminder = r

	e.Reminder.Start()

	return nil
}

func (e *Event) RemoveReminder() {
	e.Reminder.Stop()

	e.Reminder = nil
}
