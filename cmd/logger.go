package cmd

import (
	"sync"
	"time"
)

type HistoryType string

const (
	Input    HistoryType = "INPUT"
	Output   HistoryType = "OUTPUT"
	Reminder HistoryType = "REMINDER"
	Error    HistoryType = "ERROR"
)

type History struct {
	historyType HistoryType
	at          time.Time
	details     string
}

type Logger struct {
	history []History
}

var mu = sync.Mutex{}

func (l *Logger) Save(historyType HistoryType, details string) {
	at := time.Now()

	mu.Lock()
	l.history = append(l.history, History{historyType, at, details})
	mu.Unlock()
}

func (l *Logger) GetHistory() []History {
	return l.history
}
