package logger

import (
	"fmt"
	"log"
	"os"
)

var (
	infoLogger     *log.Logger
	errorLogger    *log.Logger
	reminderLogger *log.Logger
	inputLogger    *log.Logger
	outputLogger   *log.Logger
)

func InitLogger(filename string) (*os.File, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return file, fmt.Errorf("init logger err: %w", err)
	}

	infoLogger = log.New(file, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLogger = log.New(file, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
	reminderLogger = log.New(file, "REMINDER: ", log.Ldate|log.Ltime|log.Lshortfile)
	inputLogger = log.New(file, "INPUT: ", log.Ldate|log.Ltime|log.Lshortfile)
	outputLogger = log.New(file, "OUTPUT: ", log.Ldate|log.Ltime|log.Lshortfile)

	return file, nil
}

func Info(msg string) {
	infoLogger.Output(2, msg)
}

func Error(msg string) {
	errorLogger.Output(2, msg)
}

func Reminder(msg string) {
	reminderLogger.Output(2, msg)
}

func Input(msg string) {
	inputLogger.Output(2, msg)
}

func Output(msg string) {
	outputLogger.Output(2, msg)
}
