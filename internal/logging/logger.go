package logging

import (
	"os"
	"sync"

	"github.com/rs/zerolog"
)

var (
	globalLogger zerolog.Logger
	once         sync.Once
)

// Logger returns a process-wide zerolog logger configured with sane defaults.
func Logger() zerolog.Logger {
	once.Do(func() {
		output := zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: "15:04:05"}
		globalLogger = zerolog.New(output).With().Timestamp().Logger()
	})
	return globalLogger
}
