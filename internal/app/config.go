package app

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Host               string
	Port               int
	DefaultRoomSize    int
	ChatHistoryLimit   int
	WebSocketReadLimit int64
	WriteTimeout       time.Duration
}

func LoadConfig() Config {
	return Config{
		Host:               getEnv("HOST", "0.0.0.0"),
		Port:               getEnvInt("PORT", 8080),
		DefaultRoomSize:    getEnvInt("DEFAULT_ROOM_CAPACITY", 4),
		ChatHistoryLimit:   getEnvInt("CHAT_HISTORY_LIMIT", 100),
		WebSocketReadLimit: int64(getEnvInt("WS_READ_LIMIT_BYTES", 1<<20)),
		WriteTimeout:       time.Duration(getEnvInt("WRITE_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}

func (c Config) Address() string {
	return c.Host + ":" + strconv.Itoa(c.Port)
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}
