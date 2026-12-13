package calendar

import (
	"errors"
	"time"
)

func (c *Calendar) Notify(msg string) {
	c.Notification <- msg
}

func (c *Calendar) SetEventReminder(eventKey, message string, d time.Duration) error {
	e, ok := c.calendarEvents[eventKey]
	if !ok {
		return errors.New("event not found")
	}

	err := e.AddReminder(message, d, c.Notify)
	if err != nil {
		return err
	}

	return nil
}

func (c *Calendar) CancelEventReminder(eventKey string) error {
	e, ok := c.calendarEvents[eventKey]
	if !ok {
		return errors.New("event not found")
	}

	e.RemoveReminder()

	return nil
}
