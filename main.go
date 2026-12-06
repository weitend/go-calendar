package main

import (
	"fmt"
	"time"

	"github.com/weitend/go-calendar/calendar"
	"github.com/weitend/go-calendar/events"
)

func main() {
	e := events.Event{
		Title:   "Встреча",
		StartAt: time.Now(),
	}

	calendar.AddEvent("event1", e)
	fmt.Println("Календарь обновлен")
}
