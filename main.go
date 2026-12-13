package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/weitend/go-calendar/calendar"
	"github.com/weitend/go-calendar/cmd"
	"github.com/weitend/go-calendar/events"
	"github.com/weitend/go-calendar/logger"
	"github.com/weitend/go-calendar/reminder"
	"github.com/weitend/go-calendar/storage"
)

func main() {
	logFile, err := logger.InitLogger("app.log")
	if err != nil {
		fmt.Println(err)
	}
	defer logFile.Close()

	s := storage.NewJsonStorage("calendar.json")
	c := calendar.NewCalendar(s)

	err = c.Load()
	if err != nil {
		fmt.Println(err)
		return
	}

	err = c.SetEventReminder("5b81eeec-1a12-469d-bafc-22bd8172e37a", "REMINDEEER", time.Second)
	if errors.Is(err, reminder.ErrEmptyMessage) {
		fmt.Println("Can't set reminder with empty message")
	}
	if errors.Is(err, events.ErrNegativeDuration) {
		fmt.Println("Cant' set reminder with negative duration")
	}

	cli := cmd.NewCmd(c)
	cli.Run()
}
