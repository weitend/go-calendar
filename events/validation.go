package events

import (
	"regexp"
)

func isEventTitleCorrect(title string) bool {
	pattern := "^[a-zA-Z0-9 ]{3,50}$"
	matched, err := regexp.MatchString(pattern, title) // проверка
	if err != nil {
		return false
	}
	return matched
}
