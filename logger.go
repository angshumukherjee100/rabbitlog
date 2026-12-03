// Package rabbitlog is a thin wrapper around uber-go/zap that builds a
// ready-to-use logger from functional options.
package rabbitlog

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// options holds the settings collected from Option values.
type options struct {
	level       string
	format      string
	output      string
	development bool
}

// Option configures a logger built by New or NewSugared.
type Option func(*options) error

// WithLevel sets the minimum level to log: "debug", "info", "warn" or "error".
// The default is "info".
func WithLevel(level string) Option {
	return func(o *options) error {
		var l zapcore.Level
		if err := l.UnmarshalText([]byte(level)); err != nil {
			return fmt.Errorf("rabbitlog: invalid level %q: %w", level, err)
		}
		o.level = level
		return nil
	}
}

// WithFormat sets the output encoding: "json" or "console". By default it is
// console in development mode and json otherwise.
func WithFormat(format string) Option {
	return func(o *options) error {
		if format != "json" && format != "console" {
			return fmt.Errorf("rabbitlog: invalid format %q: want \"json\" or \"console\"", format)
		}
		o.format = format
		return nil
	}
}

// WithOutput sets where logs are written: "stdout", "stderr" or a file path.
// The default is "stderr".
func WithOutput(output string) Option {
	return func(o *options) error {
		o.output = output
		return nil
	}
}

// WithDevelopment enables zap's development mode (stack traces on warnings,
// panics on DPanic) and, unless a format is set, console output.
func WithDevelopment(development bool) Option {
	return func(o *options) error {
		o.development = development
		return nil
	}
}

// New builds a *zap.Logger from opts. Later options override earlier ones.
func New(opts ...Option) (*zap.Logger, error) {
	var o options
	for _, opt := range opts {
		if err := opt(&o); err != nil {
			return nil, err
		}
	}

	level := zapcore.InfoLevel
	if o.level != "" {
		if err := level.UnmarshalText([]byte(o.level)); err != nil {
			return nil, fmt.Errorf("rabbitlog: invalid level %q: %w", o.level, err)
		}
	}

	var zcfg zap.Config
	if o.development {
		zcfg = zap.NewDevelopmentConfig()
	} else {
		zcfg = zap.NewProductionConfig()
	}
	zcfg.Level = zap.NewAtomicLevelAt(level)

	switch o.format {
	case "":
		// Keep the encoding chosen by development mode.
	case "json":
		zcfg.Encoding = "json"
		zcfg.EncoderConfig = zap.NewProductionEncoderConfig()
	case "console":
		zcfg.Encoding = "console"
		zcfg.EncoderConfig = zap.NewDevelopmentEncoderConfig()
	}

	if o.output != "" {
		zcfg.OutputPaths = []string{o.output}
	}

	return zcfg.Build()
}

// NewSugared is like New but returns the more convenient (slower)
// *zap.SugaredLogger.
func NewSugared(opts ...Option) (*zap.SugaredLogger, error) {
	l, err := New(opts...)
	if err != nil {
		return nil, err
	}
	return l.Sugar(), nil
}
