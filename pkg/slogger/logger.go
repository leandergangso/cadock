package slogger

import (
	"io"
	"log/slog"
)

// idea add event/hooks to be able to trigger code based on level.
// e.g. send error msg to telegram
// log.OnError(ctx context.Context, msg string, attr ...slog.Attrs) { err := telegram.SendMsg(chatID, formatedMsg); log.Error(err) }

type logFactory struct {
	level string
	w     io.Writer
}

func NewFactory(level string, stderr io.Writer) *logFactory {
	return &logFactory{
		level: level,
		w:     stderr,
	}
}

func (f *logFactory) NewLogger(prefix string) *slog.Logger {
	level := slog.LevelInfo.Level()
	switch f.level {
	case "debug":
		level = slog.LevelDebug.Level()
	case "warn":
		level = slog.LevelWarn.Level()
	case "error":
		level = slog.LevelError.Level()
	}
	return slog.New(NewHandler(prefix, f.w, &slog.HandlerOptions{
		AddSource: f.level == "debug",
		Level:     level,
	}))
}
