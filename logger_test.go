package rabbitlog_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/zap/zapcore"

	"github.com/angshumukherjee100/rabbitlog"
)

func TestNewLevels(t *testing.T) {
	tests := []struct {
		name        string
		cfg         rabbitlog.Config
		wantEnabled map[zapcore.Level]bool
	}{
		{
			name: "empty level defaults to info",
			cfg:  rabbitlog.Config{},
			wantEnabled: map[zapcore.Level]bool{
				zapcore.DebugLevel: false,
				zapcore.InfoLevel:  true,
				zapcore.ErrorLevel: true,
			},
		},
		{
			name: "debug enables everything",
			cfg:  rabbitlog.Config{Level: "debug"},
			wantEnabled: map[zapcore.Level]bool{
				zapcore.DebugLevel: true,
				zapcore.InfoLevel:  true,
			},
		},
		{
			name: "error suppresses warn",
			cfg:  rabbitlog.Config{Level: "error", Development: true},
			wantEnabled: map[zapcore.Level]bool{
				zapcore.WarnLevel:  false,
				zapcore.ErrorLevel: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, err := rabbitlog.New(tt.cfg)
			if err != nil {
				t.Fatalf("New(%+v) error = %v", tt.cfg, err)
			}
			for lvl, want := range tt.wantEnabled {
				if got := l.Core().Enabled(lvl); got != want {
					t.Errorf("New(%+v).Core().Enabled(%v) = %v; want %v", tt.cfg, lvl, got, want)
				}
			}
		})
	}
}

func TestNewInvalidLevel(t *testing.T) {
	if _, err := rabbitlog.New(rabbitlog.Config{Level: "loud"}); err == nil {
		t.Error("New(Level: \"loud\") error = nil; want error")
	}
}

func TestNewOutputFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	l, err := rabbitlog.New(rabbitlog.Config{Output: path})
	if err != nil {
		t.Fatalf("New(Output: %q) error = %v", path, err)
	}
	l.Info("hello file")
	if err := l.Sync(); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	if !strings.Contains(string(b), "hello file") {
		t.Errorf("log file = %q; want it to contain %q", b, "hello file")
	}
}

func TestNewSugared(t *testing.T) {
	s, err := rabbitlog.NewSugared(rabbitlog.Config{})
	if err != nil {
		t.Fatalf("NewSugared() error = %v", err)
	}
	if s == nil {
		t.Error("NewSugared() = nil; want logger")
	}
}

func ExampleNew() {
	log, err := rabbitlog.New(rabbitlog.Config{Level: "debug", Development: true})
	if err != nil {
		panic(err)
	}
	defer log.Sync() //nolint:errcheck // Sync on stderr commonly fails; safe to ignore.

	log.Info("server started")
}
