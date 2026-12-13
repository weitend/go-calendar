package cmd

import (
	"fmt"

	"github.com/c-bata/go-prompt"
	"github.com/weitend/go-calendar/calendar"
	"github.com/weitend/go-calendar/logger"
)

var suggestions = []prompt.Suggest{
	{Text: "add", Description: "Добавить событие"},
	{Text: "remove", Description: "Удалить событие"},
	{Text: "update", Description: "Изменить событие"},
	{Text: "list", Description: "Показать все события"},
	{Text: "help", Description: "Показать справку"},
	{Text: "exit", Description: "Выйти из программы"},
	{Text: "log", Description: "Показать историю ввода/вывода"},
}

type Cmd struct {
	calendar *calendar.Calendar
	logger   *Logger
}

func NewCmd(calendar *calendar.Calendar) *Cmd {
	return &Cmd{
		calendar: calendar,
		logger:   &Logger{},
	}
}

func (c *Cmd) Run() {
	go func() {
		for msg := range c.calendar.Notification {
			fmt.Println(msg)
			logger.Reminder(msg)
		}
	}()

	p := prompt.New(
		c.executor,
		c.completer,
		prompt.OptionPrefix("> "),
	)
	p.Run()
}
