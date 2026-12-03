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
	// Development switches to human-readable console output with stack traces
	// on warnings. When false, output is JSON (production).
	Development bool
	// Output is where logs are written: "stdout", "stderr" or a file path.
	// Empty defaults to "stderr".
	Output string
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
	if cfg.Output != "" {
		zcfg.OutputPaths = []string{cfg.Output}
	}

	return zcfg.Build()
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
