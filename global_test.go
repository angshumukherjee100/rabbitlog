package rabbitlog_test

import (
	"testing"

	"go.uber.org/zap"

	"github.com/angshumukherjee100/rabbitlog/v2"
)

func TestReplaceGlobals(t *testing.T) {
	before := rabbitlog.L()
	custom := zap.NewExample()

	restore := rabbitlog.ReplaceGlobals(custom)
	if got := rabbitlog.L(); got != custom {
		t.Errorf("L() after ReplaceGlobals = %p; want %p", got, custom)
	}
	if rabbitlog.S() == nil {
		t.Error("S() = nil; want sugared logger")
	}

	restore()
	if got := rabbitlog.L(); got != before {
		t.Errorf("L() after restore = %p; want %p", got, before)
	}
}
