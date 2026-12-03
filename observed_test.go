package rabbitlog_test

import (
	"context"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/angshumukherjee100/rabbitlog/v2"
)

func TestNewObserved(t *testing.T) {
	l, logs := rabbitlog.NewObserved(zapcore.InfoLevel)

	l.Debug("dropped")
	l.Info("kept", zap.String("k", "v"))
	l.Error("also kept")

	entries := logs.All()
	if len(entries) != 2 {
		t.Fatalf("len(logs.All()) = %d; want 2 (debug must be filtered)", len(entries))
	}
	if got := entries[0].Message; got != "kept" {
		t.Errorf("entries[0].Message = %q; want %q", got, "kept")
	}
	if got := entries[0].ContextMap()["k"]; got != "v" {
		t.Errorf("entries[0] field k = %v; want %q", got, "v")
	}
	if got := entries[1].Level; got != zapcore.ErrorLevel {
		t.Errorf("entries[1].Level = %v; want %v", got, zapcore.ErrorLevel)
	}
}

// TestContextLoggerFields checks that fields added before WithContext show up
// on entries logged through FromContext.
func TestContextLoggerFields(t *testing.T) {
	l, logs := rabbitlog.NewObserved(zapcore.DebugLevel)
	ctx := rabbitlog.WithContext(context.Background(), l.With(zap.String("request_id", "abc")))

	rabbitlog.FromContext(ctx).Info("handled")

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("len(logs.All()) = %d; want 1", len(entries))
	}
	if got := entries[0].ContextMap()["request_id"]; got != "abc" {
		t.Errorf("entry field request_id = %v; want %q", got, "abc")
	}
}
