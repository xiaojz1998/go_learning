package logger

import (
	"log"
	"os"
)

func New() *log.Logger {
	return log.New(os.Stdout, "[task-api] ", log.LstdFlags|log.Lmicroseconds)
}
