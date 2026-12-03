package rabbitlog_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/zap/zapcore"

	"github.com/angshumukherjee100/rabbitlog/v2"
)

func TestNewLevels(t *testing.T) {
	tests := []struct {
		name        string
		opts        []rabbitlog.Option
		wantEnabled map[zapcore.Level]bool
	}{
		{
			name: "no options defaults to info",
			wantEnabled: map[zapcore.Level]bool{
				zapcore.DebugLevel: false,
				zapcore.InfoLevel:  true,
				zapcore.ErrorLevel: true,
			},
		},
		{
			name: "debug enables everything",
			opts: []rabbitlog.Option{rabbitlog.WithLevel("debug")},
			wantEnabled: map[zapcore.Level]bool{
				zapcore.DebugLevel: true,
				zapcore.InfoLevel:  true,
			},
		},
		{
			name: "error suppresses warn",
			opts: []rabbitlog.Option{rabbitlog.WithLevel("error"), rabbitlog.WithDevelopment(true)},
			wantEnabled: map[zapcore.Level]bool{
				zapcore.WarnLevel:  false,
				zapcore.ErrorLevel: true,
			},
		},
		{
			name: "later option wins",
			opts: []rabbitlog.Option{rabbitlog.WithLevel("debug"), rabbitlog.WithLevel("error")},
			wantEnabled: map[zapcore.Level]bool{
				zapcore.DebugLevel: false,
				zapcore.ErrorLevel: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, err := rabbitlog.New(tt.opts...)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			for lvl, want := range tt.wantEnabled {
				if got := l.Core().Enabled(lvl); got != want {
					t.Errorf("New().Core().Enabled(%v) = %v; want %v", lvl, got, want)
				}
			}
		})
	}
}

func TestNewInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		opt  rabbitlog.Option
	}{
		{name: "invalid level", opt: rabbitlog.WithLevel("loud")},
		{name: "invalid format", opt: rabbitlog.WithFormat("xml")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := rabbitlog.New(tt.opt); err == nil {
				t.Error("New() error = nil; want error")
			}
		})
	}
}

func TestNewOutputFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	l, err := rabbitlog.New(rabbitlog.WithOutput(path))
	if err != nil {
		t.Fatalf("New(WithOutput(%q)) error = %v", path, err)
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

func TestNewFormat(t *testing.T) {
	tests := []struct {
		name     string
		opts     []rabbitlog.Option
		wantJSON bool
	}{
		{name: "default is json", wantJSON: true},
		{name: "development defaults to console", opts: []rabbitlog.Option{rabbitlog.WithDevelopment(true)}, wantJSON: false},
		{name: "json overrides development", opts: []rabbitlog.Option{rabbitlog.WithDevelopment(true), rabbitlog.WithFormat("json")}, wantJSON: true},
		{name: "console overrides production", opts: []rabbitlog.Option{rabbitlog.WithFormat("console")}, wantJSON: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.log")
			opts := append([]rabbitlog.Option{rabbitlog.WithOutput(path)}, tt.opts...)
			l, err := rabbitlog.New(opts...)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			l.Info("hello format")
			if err := l.Sync(); err != nil {
				t.Fatalf("Sync() error = %v", err)
			}

			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile(%q) error = %v", path, err)
			}
			if got := json.Valid(bytes.TrimSpace(b)); got != tt.wantJSON {
				t.Errorf("New() output %q: valid JSON = %v; want %v", b, got, tt.wantJSON)
			}
		})
	}
}

func TestNewSugared(t *testing.T) {
	s, err := rabbitlog.NewSugared()
	if err != nil {
		t.Fatalf("NewSugared() error = %v", err)
	}
	if s == nil {
		t.Error("NewSugared() = nil; want logger")
	}
}

func ExampleNew() {
	log, err := rabbitlog.New(rabbitlog.WithLevel("debug"), rabbitlog.WithDevelopment(true))
	if err != nil {
		panic(err)
	}
	defer log.Sync() //nolint:errcheck // Sync on stderr commonly fails; safe to ignore.

	log.Info("server started")
}
