package events

import "testing"

func TestIsEventTitleCorrect(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  bool
	}{
		{"valid mixed", "aBo 123", true},
		{"valid exact min length (3)", "abc", true},
		{"valid exact max length (50)", "Project planning meeting with the entire team 2026", true},
		{"valid only numbers", "1234567890", true},
		{"valid only letters", "abcdefg", true},

		{"empty string", "", false},
		{"too short (2 chars)", "12", false},
		{"too long (51 chars)", "Project planning meeting with the entire team 20261", false},
		{"cyrillic chars", "аБж 123", false},
		{"special characters", "Meeting!", false},
		{"newline character", "Hello\nWorld", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isEventTitleCorrect(tt.title)
			if got != tt.want {
				t.Errorf("isEventTitleCorrect(%q) = %t; want %t", tt.title, got, tt.want)
			}
		})
	}
}
