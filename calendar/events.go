package calendar

import (
	"errors"

	"github.com/weitend/go-calendar/events"
)

func (c *Calendar) GetEvents() (EventsMap, error) {
	if len(c.calendarEvents) == 0 {
		return nil, errors.New("список событий пуст")
	}

	return c.calendarEvents, nil
}

func (c *Calendar) AddEvent(title string, date string, priority events.Priority) (*events.Event, error) {
	e, err := events.NewEvent(title, date, priority)
	if err != nil {
		return &events.Event{}, err
	}

	c.calendarEvents[e.ID] = e

	return e, nil
}

func (c *Calendar) DeleteEvent(key string) error {
	e, ok := c.calendarEvents[key]
	if !ok {
		return errors.New("событие для удаления не найдено")
	}

	delete(c.calendarEvents, e.ID)

	return nil
}

func (c *Calendar) EditEvent(key string, name string, startedAt string, priority events.Priority) error {
	e, ok := c.calendarEvents[key]
	if !ok {
		return errors.New("событие не изменено: событие не найдено")

	}

	err := e.UpdateEvent(name, startedAt, priority)
	if err != nil {
		return err

	}

	return nil
}
