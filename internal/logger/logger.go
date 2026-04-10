package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

func Init(level string, format string) zerolog.Logger {
	var output io.Writer = os.Stdout

	if format == "console" {
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
	}

	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.InfoLevel
	}

	logger := zerolog.New(output).
		With().
		Timestamp().
		Str("app", "fusion-client").
		Logger().
		Level(lvl)

	zerolog.SetGlobalLevel(lvl)

	return logger
}
