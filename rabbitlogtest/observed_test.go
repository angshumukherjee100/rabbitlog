package rabbitlogtest_test

import (
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/angshumukherjee100/rabbitlog/v2/rabbitlogtest"
)

func TestNewObserved(t *testing.T) {
	l, logs := rabbitlogtest.NewObserved(zapcore.InfoLevel)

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
