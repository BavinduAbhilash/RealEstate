package config

import (
	"os"
	"strconv"
	"strings"
)

type Loader struct {
	values map[string]string
}

func FromEnv() Loader {
	return Loader{values: map[string]string{}}
}

func FromMap(values map[string]string) Loader {
	copyValues := make(map[string]string, len(values))
	for key, value := range values {
		copyValues[key] = value
	}
	return Loader{values: copyValues}
}

func (l Loader) String(key string, fallback string) string {
	if value, ok := l.values[key]; ok && value != "" {
		return value
	}
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func (l Loader) Bool(key string, fallback bool) bool {
	value := l.String(key, "")
	if value == "" {
		return fallback
	}
	switch strings.ToLower(value) {
	case "1", "true", "yes", "y", "on":
		return true
	case "0", "false", "no", "n", "off":
		return false
	default:
		return fallback
	}
}

func (l Loader) Int(key string, fallback int) int {
	value := l.String(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
