package rabbitlog_test

import (
	"context"
	"testing"

	"go.uber.org/zap"

	"github.com/angshumukherjee100/rabbitlog/v2"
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

func TestFromContextDefaultGlobalIsUsable(t *testing.T) {
	// With no ReplaceGlobals call the fallback is zap's no-op logger; it must
	// not be nil and must not panic.
	got := rabbitlog.FromContext(context.Background())
	if got == nil {
		t.Fatal("FromContext() = nil; want non-nil logger")
	}
	got.Info("must not panic")
}
