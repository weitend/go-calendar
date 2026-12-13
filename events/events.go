package events

import (
	"errors"
	"time"

	"github.com/araddon/dateparse"
	"github.com/weitend/go-calendar/reminder"
	"github.com/weitend/go-calendar/utils"
)

type Event struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	StartAt  time.Time `json:"start_at"`
	Priority Priority
	Reminder *reminder.Reminder
}

func NewEvent(title string, dateStr string, priority Priority) (*Event, error) {
	t, err := dateparse.ParseAny(dateStr)
	if err != nil {
		return &Event{}, errors.New("неверный формат даты")
	}

	isTitleCorrect := isEventTitleCorrect(title)
	if !isTitleCorrect {
		return &Event{}, errors.New("неверный заголовок")
	}

	err = priority.Validate()
	if err != nil {
		return &Event{}, err
	}

	return &Event{
		ID:       utils.GetNextID(),
		Title:    title,
		StartAt:  t,
		Priority: priority,
		Reminder: nil,
	}, nil
}

func (e *Event) UpdateEvent(title string, startAt string, priority Priority) error {
	t, err := dateparse.ParseAny(startAt)
	if err != nil {
		return errors.New("неверный формат даты")
	}

	isTitleCorrect := isEventTitleCorrect(title)
	if !isTitleCorrect {
		return errors.New("неверный заголовок")
	}

	err = priority.Validate()
	if err != nil {
		return err
	}

	e.Title = title
	e.StartAt = t
	e.Priority = priority

	return nil
}
