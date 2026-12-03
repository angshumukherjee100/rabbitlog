package rabbitlog_test

import (
	"context"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/angshumukherjee100/rabbitlog/v2"
	"github.com/angshumukherjee100/rabbitlog/v2/rabbitlogtest"
)

func TestFromContext(t *testing.T) {
	stored := zap.NewExample()
	global := zap.NewExample()
	t.Cleanup(rabbitlog.ReplaceGlobals(global))

	tests := []struct {
		name string
		ctx  context.Context
		want *zap.Logger
	}{
		{name: "stored logger is returned", ctx: rabbitlog.NewContext(context.Background(), stored), want: stored},
		{name: "empty context falls back to global", ctx: context.Background(), want: global},
		{name: "nil logger falls back to global", ctx: rabbitlog.NewContext(context.Background(), nil), want: global},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rabbitlog.FromContext(tt.ctx); got != tt.want {
				t.Errorf("FromContext() = %p; want %p", got, tt.want)
			}
		})
	}
}

// TestContextLoggerFields checks that fields added before NewContext show up
// on entries logged through FromContext.
func TestContextLoggerFields(t *testing.T) {
	l, logs := rabbitlogtest.NewObserved(zapcore.DebugLevel)
	ctx := rabbitlog.NewContext(context.Background(), l.With(zap.String("request_id", "abc")))

	rabbitlog.FromContext(ctx).Info("handled")

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("len(logs.All()) = %d; want 1", len(entries))
	}
	if got := entries[0].ContextMap()["request_id"]; got != "abc" {
		t.Errorf("entry field request_id = %v; want %q", got, "abc")
	}
}

func TestFromContextDefaultGlobalIsUsable(t *testing.T) {
	// With no ReplaceGlobals call the fallback is zap's no-op logger; it must
	// not be nil and must not panic.
	got := rabbitlog.FromContext(context.Background())
	if got == nil {
		t.Fatal("FromContext() = nil; want non-nil logger")
	}
	got.Info("must not panic")
}
