package ids

import "github.com/google/uuid"

func NewUUID() string {
	return uuid.NewString()
}

func IsUUID(value string) bool {
	_, err := uuid.Parse(value)
	return err == nil
}
