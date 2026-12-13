package calendar

import (
	"github.com/weitend/go-calendar/events"
	"github.com/weitend/go-calendar/storage"
)

type EventsMap map[string]*events.Event

type Calendar struct {
	calendarEvents EventsMap
	storage        storage.Store
	Notification   chan string
}

func NewCalendar(storage storage.Store) *Calendar {
	calendarEvents := make(EventsMap)
	notification := make(chan string)

	return &Calendar{
		calendarEvents,
		storage,
		notification,
	}
}
