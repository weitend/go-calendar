package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
	"github.com/weitend/go-calendar/events"
	"github.com/weitend/go-calendar/logger"
)

func (c *Cmd) executor(input string) {
	if strings.TrimSpace(input) != "" {
		logger.Input(input)
	}

	parts, err := shlex.Split(input)
	if err != nil {
		fmt.Println(err)
		logger.Error(err.Error())
		return
	}

	if len(parts) != 0 {
		cmd := strings.ToLower(parts[0])

		switch cmd {
		case "add":
			add(c, parts)
		case "remove":
			remove(c, parts)
		case "update":
			update(c, parts)
		case "list":
			list(c)
		case "help":
			help(c, suggestions)
		case "log":
			showLog(c)
		case "exit":
			exit(c)
		default:
			defaultFunc(c)
		}
	}
}

func add(c *Cmd, parts []string) {
	if len(parts) < 4 {
		msg := "Формат: add \"название события\" \"дата и время\" \"приоритет\""

		fmt.Println(msg)
		logger.Output(msg)
		return
	}

	title := parts[1]
	date := parts[2]
	priority := events.Priority(parts[3])

	e, err := c.calendar.AddEvent(title, date, priority)
	if err != nil {
		msg := "Ошибка добавления: " + err.Error()

		fmt.Println(msg)
		logger.Error(msg)
	} else {
		msg := "Событие: " + e.Title + " добавлено"

		fmt.Println(msg)
		logger.Output(msg)
	}

	c.calendar.Save()
}

func remove(c *Cmd, parts []string) {
	if len(parts) < 2 {
		msg := "Формат: remove \"ID события\""

		fmt.Println(msg)
		logger.Output(msg)
		return
	}

	id := parts[1]

	err := c.calendar.DeleteEvent(id)
	if err != nil {
		msg := "Ошибка удаления: " + err.Error()

		fmt.Println(msg)
		logger.Error(msg)
	} else {
		msg := "Событие по ID: " + id + " удалено"

		fmt.Println(msg)
		logger.Output(msg)
	}

	c.calendar.Save()
}

func update(c *Cmd, parts []string) {
	if len(parts) < 5 {
		msg := "Формат: update \"ID события\" \"новое название события\" \"новые дата и время\" \"новый приоритет\""

		fmt.Println(msg)
		logger.Output(msg)
		return
	}

	id := parts[1]
	title := parts[2]
	date := parts[3]
	priority := events.Priority(parts[4])

	err := c.calendar.EditEvent(id, title, date, priority)
	if err != nil {
		msg := "Ошибка изменения: " + err.Error()

		fmt.Println(msg)
		logger.Error(msg)
	} else {
		msg := "Событие по ID: " + id + " изменено"

		fmt.Println(msg)
		logger.Output(msg)
	}

	c.calendar.Save()
}

func list(c *Cmd) {
	events, err := c.calendar.GetEvents()
	if err != nil {
		msg := "Ошибка вывода событий: " + err.Error()

		fmt.Println(msg)
		logger.Error(msg)
		return
	}

	for _, event := range events {
		msg := fmt.Sprintf("event ID: %s\n%s - %s\n", event.ID, event.Title, event.StartAt.Format("2006-01-02 15:04"))

		fmt.Println(msg)
		logger.Output(strings.TrimSpace(msg))
	}
}

func help(c *Cmd, suggestions []prompt.Suggest) {
	for _, item := range suggestions {
		msg := item.Text + " - " + item.Description

		fmt.Println(msg)
		logger.Output(msg)
	}
}

func showLog(c *Cmd) {
	for _, entry := range c.logger.GetHistory() {
		fmt.Printf("[%s] [%s] %s\n", entry.at.Format("2006-01-02 15:04:05"), entry.historyType, entry.details)
	}
}

func exit(c *Cmd) {
	c.calendar.Save()
	close(c.calendar.Notification)

	os.Exit(0)
}

func defaultFunc(c *Cmd) {
	msg := "Неизвестная команда:\nВведите 'help' для списка команд"

	fmt.Println(msg)
	logger.Output(msg)
}
