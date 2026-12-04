package rabbitlog_test

import (
	"context"
	"testing"

	"go.uber.org/zap"

	"github.com/angshumukherjee100/rabbitlog"
)

type otherKey struct{}

func TestFromContextDerived(t *testing.T) {
	l := zap.NewExample()
	parent := rabbitlog.WithContext(context.Background(), l)

	withValue := context.WithValue(parent, otherKey{}, "x")
	withCancel, cancel := context.WithCancel(withValue)
	defer cancel()

	tests := []struct {
		name string
		ctx  context.Context
	}{
		{name: "through WithValue", ctx: withValue},
		{name: "through WithCancel", ctx: withCancel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rabbitlog.FromContext(tt.ctx); got != l {
				t.Errorf("FromContext() = %p; want %p", got, l)
			}
		})
	}
}

func TestFromContext(t *testing.T) {
	l := zap.NewExample()

	tests := []struct {
		name string
		ctx  context.Context
		want *zap.Logger // nil means "any usable no-op logger"
	}{
		{name: "stored logger is returned", ctx: rabbitlog.WithContext(context.Background(), l), want: l},
		{name: "empty context gives a usable logger", ctx: context.Background()},
		{name: "nil logger gives a usable logger", ctx: rabbitlog.WithContext(context.Background(), nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := rabbitlog.FromContext(tt.ctx)
			if got == nil {
				t.Fatal("FromContext() = nil; want non-nil logger")
			}
			if tt.want != nil && got != tt.want {
				t.Errorf("FromContext() = %p; want %p", got, tt.want)
			}
			got.Info("must not panic")
		})
	}
}
