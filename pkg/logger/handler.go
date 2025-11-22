package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"runtime"
	"strings"
	"sync"
	"time"
)

type (
	HandlerOptions struct {
		Level      slog.Level
		StackTrace int
	}
	Handler struct {
		group   string
		attrs   []slog.Attr
		options *HandlerOptions
		writer  io.Writer
		mu      sync.Mutex
	}
)

func NewHandler(w io.Writer, options *HandlerOptions) slog.Handler {
	return &Handler{
		options: options,
		writer:  w,
	}
}

func (h *Handler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= h.options.Level
}

func (h *Handler) Handle(ctx context.Context, record slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	buff := strings.Builder{}

	buff.WriteString(fmt.Sprintf("%s [%s]: %s ", record.Time.Format(time.RFC3339), record.Level, record.Message))

	if record.NumAttrs() > 0 {
		recordAttrs := h.formatRecordAttrs(record)
		if h.group != "" {
			buff.WriteString(fmt.Sprintf("[%s: {%s}]", h.group, strings.Join(recordAttrs, ", ")))
		} else {
			buff.WriteString(fmt.Sprintf("[%s]", strings.Join(recordAttrs, ", ")))
		}
	}

	if len(h.attrs) > 0 {
		handlerAttrs := h.formatHandlerAttrs()
		buff.WriteString(fmt.Sprintf("[%s]", strings.Join(handlerAttrs, ", ")))
	}

	fmt.Fprintln(h.writer, strings.Trim(buff.String(), " "))

	if record.Level == slog.LevelError {
		fmt.Fprintln(h.writer, h.getStackTrace())
	}
	return nil
}

func (h *Handler) formatRecordAttrs(record slog.Record) []string {
	var recordAttrs []string
	record.Attrs(func(a slog.Attr) bool {
		recordAttrs = append(recordAttrs, h.formatAttr(a))
		return true
	})
	return recordAttrs
}

func (h *Handler) formatHandlerAttrs() []string {
	attrs := make([]string, len(h.attrs))
	for i, attr := range h.attrs {
		attrs[i] = h.formatAttr(attr)
	}
	return attrs
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}
	return &Handler{
		options: h.options,
		writer:  h.writer,
		attrs:   append(h.attrs, attrs...),
		group:   h.group,
	}
}

func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	return &Handler{
		options: h.options,
		writer:  h.writer,
		attrs:   h.attrs[:],
		group:   name,
	}
}

func (h *Handler) getStackTrace() string {
	var pcs [32]uintptr
	var strBuilder strings.Builder

	n := runtime.Callers(5, pcs[:])
	if n > h.options.StackTrace {
		n = n - h.options.StackTrace
	}

	for i, pc := range pcs[:n] {
		fn := runtime.FuncForPC(pc)
		file, line := fn.FileLine(pc)
		strBuilder.WriteString(fmt.Sprintf("  %s\n    %s:%d", fn.Name(), file, line))
		if i < n-1 {
			strBuilder.WriteString("\n")
		}
	}

	return strBuilder.String()
}

func (h *Handler) formatAttr(attr slog.Attr) string {
	switch attr.Value.Kind() {
	case slog.KindAny:
		return h.formatAttrAny(attr)
	case slog.KindGroup:
		values := make([]string, len(attr.Value.Group()))
		for i, a := range attr.Value.Group() {
			values[i] = h.formatAttr(a)
		}
		return fmt.Sprintf("%s: {%s}", attr.Key, strings.Join(values, ", "))
	default:
		return fmt.Sprintf("%s: %s", attr.Key, attr.Value)
	}
}

func (h *Handler) formatAttrAny(attr slog.Attr) string {
	if err, ok := attr.Value.Any().(error); ok {
		return fmt.Sprintf("%s: %s", attr.Key, err.Error())
	}

	if value, err := json.Marshal(attr.Value.Any()); err == nil {
		return fmt.Sprintf("%s: %s", attr.Key, value)
	}

	return fmt.Sprintf("%s: %v", attr.Key, attr.Value.Any())
}
