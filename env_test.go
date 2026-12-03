package rabbitlog_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/zap/zapcore"

	"github.com/angshumukherjee100/rabbitlog/v2"
)

// clearEnv blanks the LOG_* variables so the host environment can't leak in.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{rabbitlog.EnvLevel, rabbitlog.EnvFormat, rabbitlog.EnvOutput} {
		t.Setenv(k, "")
	}
}

func TestWithEnv(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "env.log")
	t.Setenv(rabbitlog.EnvLevel, "debug")
	t.Setenv(rabbitlog.EnvFormat, "console")
	t.Setenv(rabbitlog.EnvOutput, path)

	l, err := rabbitlog.New(rabbitlog.WithEnv())
	if err != nil {
		t.Fatalf("New(WithEnv()) error = %v", err)
	}
	if !l.Core().Enabled(zapcore.DebugLevel) {
		t.Error("debug not enabled; want LOG_LEVEL=debug applied")
	}
	l.Info("from env")
	if err := l.Sync(); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	if !strings.Contains(string(b), "from env") {
		t.Errorf("log file = %q; want it to contain %q (LOG_OUTPUT applied)", b, "from env")
	}
}

func TestWithEnvUnsetKeepsEarlierOptions(t *testing.T) {
	clearEnv(t)

	l, err := rabbitlog.New(rabbitlog.WithLevel(zapcore.ErrorLevel), rabbitlog.WithEnv())
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if l.Core().Enabled(zapcore.WarnLevel) {
		t.Error("warn enabled; want unset env to leave WithLevel(ErrorLevel) in place")
	}
}

func TestWithEnvInvalid(t *testing.T) {
	tests := []struct {
		name string
		key  string
		val  string
	}{
		{name: "invalid level", key: rabbitlog.EnvLevel, val: "loud"},
		{name: "invalid format", key: rabbitlog.EnvFormat, val: "xml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv(tt.key, tt.val)
			if _, err := rabbitlog.New(rabbitlog.WithEnv()); err == nil {
				t.Errorf("New(WithEnv()) with %s=%q: error = nil; want error", tt.key, tt.val)
			}
		})
	}
}
