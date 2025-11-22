package logger_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/totote05/go-toolkit/pkg/logger"
)

func TestHandler_Enabled(t *testing.T) {
	tests := []struct {
		name     string
		level    slog.Level
		optLevel slog.Level
		expected bool
	}{
		{"level below option level", slog.LevelInfo, slog.LevelWarn, false},
		{"level equal to option level", slog.LevelWarn, slog.LevelWarn, true},
		{"level above option level", slog.LevelError, slog.LevelWarn, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			options := &logger.HandlerOptions{Level: test.optLevel}
			handler := logger.NewHandler(nil, options)

			result := handler.Enabled(context.Background(), test.level)
			if result != test.expected {
				t.Errorf("Enabled() = %v, want %v", result, test.expected)
			}
		})
	}
}

func TestHandler_Handle(t *testing.T) {
	tests := []struct {
		name        string
		record      slog.Record
		recordAttrs []slog.Attr
		options     *logger.HandlerOptions
		attrs       []slog.Attr
		group       string
		wantOutput  string
	}{
		{
			name:       "info level with no attrs",
			record:     slog.NewRecord(time.Now(), slog.LevelInfo, "test message", 0),
			options:    &logger.HandlerOptions{Level: slog.LevelInfo},
			wantOutput: "[INFO]: test message",
		},
		{
			name:       "error level with stack trace",
			record:     slog.NewRecord(time.Now(), slog.LevelError, "error occurred", 0),
			options:    &logger.HandlerOptions{Level: slog.LevelInfo, StackTrace: 5},
			wantOutput: "[ERROR]: error occurred",
		},
		{
			name:       "error level with stack trace but below level",
			record:     slog.NewRecord(time.Now(), slog.LevelError, "error occurred", 0),
			options:    &logger.HandlerOptions{Level: slog.LevelInfo},
			wantOutput: "[ERROR]: error occurred",
		},
		{
			name:   "info level with attrs",
			record: slog.NewRecord(time.Now(), slog.LevelInfo, "test message", 0),
			recordAttrs: []slog.Attr{
				{Key: "key1", Value: slog.StringValue("value1")},
				{Key: "key2", Value: slog.IntValue(2)},
			},
			options:    &logger.HandlerOptions{Level: slog.LevelInfo},
			wantOutput: "[INFO]: test message [key1: value1, key2: 2]",
		},
		{
			name:    "info level with handler attrs",
			record:  slog.NewRecord(time.Now(), slog.LevelInfo, "test message", 0),
			options: &logger.HandlerOptions{Level: slog.LevelInfo},
			attrs: []slog.Attr{
				slog.String("string", "value"),
				slog.Any("int", 1),
				slog.Any("json", []string{"value"}),
				slog.Any("error", errors.New("error")),
				slog.Any("json error", func() interface{} {
					return func() ([]byte, error) {
						return nil, errors.New("json marshal error")
					}
				}()),
			},
			wantOutput: `[INFO]: test message [string: value, int: 1, json: ["value"], error: error, json error:`,
		},
		{
			name:   "info level with group",
			record: slog.NewRecord(time.Now(), slog.LevelInfo, "test message", 0),
			recordAttrs: []slog.Attr{
				{Key: "key1", Value: slog.StringValue("value1")},
			},
			options:    &logger.HandlerOptions{Level: slog.LevelInfo},
			group:      "group1",
			wantOutput: "[INFO]: test message [group1: {key1: value1}]",
		},
		{
			name:   "info level with record group",
			record: slog.NewRecord(time.Now(), slog.LevelInfo, "test message", 0),
			recordAttrs: []slog.Attr{
				slog.Group("group1", slog.Any("key1", time.Now())),
			},
			options: &logger.HandlerOptions{Level: slog.LevelInfo},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if len(test.recordAttrs) > 0 {
				test.record.AddAttrs(test.recordAttrs...)
			}

			var buf bytes.Buffer
			handler := logger.NewHandler(&buf, test.options)

			handler = handler.WithGroup(test.group)
			handler = handler.WithAttrs(test.attrs)

			err := func() error {
				return handler.Handle(context.Background(), test.record)
			}()
			if err != nil {
				t.Fatalf("Handle() error = %v", err)
			}

			gotOutput := buf.String()
			if !strings.Contains(gotOutput, test.wantOutput) {
				t.Errorf("Handle() = %v, want %v", gotOutput, test.wantOutput)
			}
		})
	}
}
