package config

import (
	"time"

	"github.com/xiaojz1998/go_learning/shared/kit/envx"
)

type Config struct {
	AppName        string
	HTTPAddr       string
	DataFile       string
	ShutdownTimout time.Duration
}

func Load() Config {
	return Config{
		AppName:        envx.String("APP_NAME", "task-api"),
		HTTPAddr:       envx.String("HTTP_ADDR", ":8080"),
		DataFile:       envx.String("DATA_FILE", "projects/task-api/data/tasks.json"),
		ShutdownTimout: time.Duration(envx.Int("SHUTDOWN_TIMEOUT_SECONDS", 5)) * time.Second,
	}
}
