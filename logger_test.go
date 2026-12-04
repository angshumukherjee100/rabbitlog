package rabbitlog_test

import (
	"bytes"
	"encoding/json"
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

func TestNewFormat(t *testing.T) {
	tests := []struct {
		name     string
		cfg      rabbitlog.Config
		wantJSON bool
	}{
		{name: "default is json", cfg: rabbitlog.Config{}, wantJSON: true},
		{name: "development defaults to console", cfg: rabbitlog.Config{Development: true}, wantJSON: false},
		{name: "json overrides development", cfg: rabbitlog.Config{Development: true, Format: "json"}, wantJSON: true},
		{name: "console overrides production", cfg: rabbitlog.Config{Format: "console"}, wantJSON: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.cfg
			cfg.Output = filepath.Join(t.TempDir(), "app.log")
			l, err := rabbitlog.New(cfg)
			if err != nil {
				t.Fatalf("New(%+v) error = %v", cfg, err)
			}
			l.Info("hello format")
			if err := l.Sync(); err != nil {
				t.Fatalf("Sync() error = %v", err)
			}

			b, err := os.ReadFile(cfg.Output)
			if err != nil {
				t.Fatalf("ReadFile(%q) error = %v", cfg.Output, err)
			}
			if got := json.Valid(bytes.TrimSpace(b)); got != tt.wantJSON {
				t.Errorf("New(%+v) output %q: valid JSON = %v; want %v", tt.cfg, b, got, tt.wantJSON)
			}
		})
	}
}

func TestNewInvalidFormat(t *testing.T) {
	if _, err := rabbitlog.New(rabbitlog.Config{Format: "xml"}); err == nil {
		t.Error("New(Format: \"xml\") error = nil; want error")
	}
}

func TestNewFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	l, err := rabbitlog.New(rabbitlog.Config{
		Output: path,
		Fields: map[string]any{"service": "api", "version": "1.2.3"},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	l.Info("with fields")
	if err := l.Sync(); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(b), &entry); err != nil {
		t.Fatalf("Unmarshal(%q) error = %v", b, err)
	}
	for k, want := range map[string]string{"service": "api", "version": "1.2.3"} {
		if got := entry[k]; got != want {
			t.Errorf("entry[%q] = %v; want %q", k, got, want)
		}
	}
}

func TestNewName(t *testing.T) {
	tests := []struct {
		name     string
		cfgName  string
		wantName any // nil means the logger key must be absent
	}{
		{name: "name is added", cfgName: "api", wantName: "api"},
		{name: "empty name adds nothing", cfgName: "", wantName: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.log")
			l, err := rabbitlog.New(rabbitlog.Config{Output: path, Name: tt.cfgName})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			l.Info("named")
			if err := l.Sync(); err != nil {
				t.Fatalf("Sync() error = %v", err)
			}

			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile(%q) error = %v", path, err)
			}
			var entry map[string]any
			if err := json.Unmarshal(bytes.TrimSpace(b), &entry); err != nil {
				t.Fatalf("Unmarshal(%q) error = %v", b, err)
			}
			if got := entry["logger"]; got != tt.wantName {
				t.Errorf("entry[\"logger\"] = %v; want %v", got, tt.wantName)
			}
		})
	}
}

func TestNewDisableStacktrace(t *testing.T) {
	tests := []struct {
		name           string
		disable        bool
		wantStacktrace bool
	}{
		{name: "stacktrace on by default", disable: false, wantStacktrace: true},
		{name: "stacktrace disabled", disable: true, wantStacktrace: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "app.log")
			l, err := rabbitlog.New(rabbitlog.Config{Output: path, DisableStacktrace: tt.disable})
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			l.Error("boom")
			if err := l.Sync(); err != nil {
				t.Fatalf("Sync() error = %v", err)
			}

			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile(%q) error = %v", path, err)
			}
			var entry map[string]any
			if err := json.Unmarshal(bytes.TrimSpace(b), &entry); err != nil {
				t.Fatalf("Unmarshal(%q) error = %v", b, err)
			}
			if _, got := entry["stacktrace"]; got != tt.wantStacktrace {
				t.Errorf("entry has stacktrace = %v; want %v", got, tt.wantStacktrace)
			}
		})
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
