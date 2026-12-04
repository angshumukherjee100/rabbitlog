// Package rabbitlog is a thin wrapper around uber-go/zap that builds a
// ready-to-use logger from a small config.
package rabbitlog

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Config controls how the logger is built.
type Config struct {
	// Level is the minimum level to log: "debug", "info", "warn" or "error".
	// Empty defaults to "info".
	Level string
	// Development enables zap's development mode (stack traces on warnings,
	// panics on DPanic) and, unless Format is set, console output. When false,
	// output is JSON (production).
	Development bool
	// Format is the output encoding: "json" or "console". Empty picks console
	// when Development is true and json otherwise.
	Format string
	// Output is where logs are written: "stdout", "stderr" or a file path.
	// Empty defaults to "stderr".
	Output string
	// Fields are attached to every log entry, e.g. {"service": "api"}.
	Fields map[string]any
	// Name is added to every entry as the logger name, e.g. "api". Empty adds
	// no name.
	Name string
	// DisableStacktrace turns off stack traces on error entries. By default
	// zap attaches them at error level and above (warn and above in
	// Development mode).
	DisableStacktrace bool
}

// New builds a *zap.Logger writing to stderr.
func New(cfg Config) (*zap.Logger, error) {
	level := zapcore.InfoLevel
	if cfg.Level != "" {
		if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
			return nil, fmt.Errorf("rabbitlog: invalid level %q: %w", cfg.Level, err)
		}
	}

	var zcfg zap.Config
	if cfg.Development {
		zcfg = zap.NewDevelopmentConfig()
	} else {
		zcfg = zap.NewProductionConfig()
	}
	zcfg.Level = zap.NewAtomicLevelAt(level)

	switch cfg.Format {
	case "":
		// Keep the encoding chosen by Development.
	case "json":
		zcfg.Encoding = "json"
		zcfg.EncoderConfig = zap.NewProductionEncoderConfig()
	case "console":
		zcfg.Encoding = "console"
		zcfg.EncoderConfig = zap.NewDevelopmentEncoderConfig()
	default:
		return nil, fmt.Errorf("rabbitlog: invalid format %q: want \"json\" or \"console\"", cfg.Format)
	}

	if cfg.Output != "" {
		zcfg.OutputPaths = []string{cfg.Output}
	}
	zcfg.InitialFields = cfg.Fields
	if cfg.DisableStacktrace {
		zcfg.DisableStacktrace = true
	}

	l, err := zcfg.Build()
	if err != nil {
		return nil, err
	}
	if cfg.Name != "" {
		l = l.Named(cfg.Name)
	}
	return l, nil
}

// NewSugared is like New but returns the more convenient (slower)
// *zap.SugaredLogger.
func NewSugared(cfg Config) (*zap.SugaredLogger, error) {
	l, err := New(cfg)
	if err != nil {
		return nil, err
	}
	return l.Sugar(), nil
}
