package utils

import "github.com/google/uuid"

func GetNextID() string {
	return uuid.New().String()
}
