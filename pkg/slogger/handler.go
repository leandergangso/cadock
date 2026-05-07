package slogger

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/fatih/color"
)

var _ slog.Handler = &Handler{} // satisfy interface check

type Handler struct {
	prefix string
	h      slog.Handler
	m      *sync.Mutex
	w      io.Writer
}

var levelToIcon = map[slog.Level]string{
	slog.LevelDebug: "(-)",
	slog.LevelInfo:  "(✓)",
	slog.LevelWarn:  "(!)",
	slog.LevelError: "(✗)",
}
var levelToColor = map[slog.Level]*color.Color{
	slog.LevelDebug: color.New(color.FgCyan),
	slog.LevelInfo:  color.New(color.FgGreen),
	slog.LevelWarn:  color.New(color.FgYellow),
	slog.LevelError: color.New(color.FgRed),
}

func NewHandler(prefix string, w io.Writer, opts *slog.HandlerOptions) *Handler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}
	var h slog.Handler
	if opts.Level == slog.LevelDebug {
		h = slog.NewTextHandler(w, &slog.HandlerOptions{
			Level:     opts.Level,
			AddSource: opts.AddSource,
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if opts.ReplaceAttr != nil {
					a = opts.ReplaceAttr(groups, a)
				}
				if a.Key == slog.LevelKey {
					level, ok := levelToIcon[a.Value.Any().(slog.Level)]
					if !ok {
						level = a.Value.Any().(slog.Level).String()
					}
					a.Value = slog.StringValue(level)
					return a
				}
				if a.Key == slog.TimeKey {
					return slog.Attr{}
				}
				return a
			},
		})
	} else {
		h = slog.NewJSONHandler(w, &slog.HandlerOptions{
			Level:     opts.Level,
			AddSource: opts.AddSource,
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if opts.ReplaceAttr != nil {
					a = opts.ReplaceAttr(groups, a)
				}
				return a
			},
		})
	}
	return &Handler{
		prefix: prefix,
		w:      w,
		m:      &sync.Mutex{},
		h:      h,
	}
}

func (h *Handler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.h.Enabled(ctx, level)
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &Handler{prefix: h.prefix, h: h.h.WithAttrs(attrs), w: h.w, m: h.m}
}

func (h *Handler) WithGroup(name string) slog.Handler {
	return &Handler{prefix: h.prefix, h: h.h.WithGroup(name), w: h.w, m: h.m}
}

var keyColor = color.New(color.FgYellow)
var valueColor = color.New(color.Faint & color.FgBlack)
var prefixColor = color.New(color.Faint&color.FgBlack, color.Italic)

func (h *Handler) Handle(ctx context.Context, r slog.Record) error {
	if !h.h.Enabled(ctx, slog.LevelDebug) {
		return h.h.Handle(ctx, r)
	}

	var sb strings.Builder

	sb.WriteString(levelToColor[r.Level].Sprint(levelToIcon[r.Level]))
	sb.WriteString(" ")
	if h.prefix != "" {
		sb.WriteString(prefixColor.Sprintf("%s ", h.prefix))
	}
	sb.WriteString(prefixColor.Sprintf("%s", r.Time.Format(time.TimeOnly)))
	sb.WriteString(" ")
	sb.WriteString(r.Message)

	if r.NumAttrs() != 0 {
		sb.WriteString(" [")
		r.Attrs(func(a slog.Attr) bool {
			sb.WriteString(keyColor.Sprintf(" %s", a.Key))
			sb.WriteString(valueColor.Sprintf("=%s", a.Value.String()))
			return true
		})
		sb.WriteString(" ]")
	}

	sb.WriteString("\n")

	h.m.Lock()
	defer h.m.Unlock()
	_, err := io.WriteString(h.w, sb.String())
	return err
}
