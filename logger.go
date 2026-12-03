// Package rabbitlog is a thin wrapper around uber-go/zap that builds a
// ready-to-use logger from functional options.
package rabbitlog

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Format is the encoding of log output.
type Format string

// Supported output formats.
const (
	JSON    Format = "json"
	Console Format = "console"
)

// options holds the settings collected from Option values. The zero value is
// the default configuration: info level, stderr, production mode.
type options struct {
	level       zapcore.Level // zero value is zapcore.InfoLevel
	format      Format
	output      string
	development bool
}

// Option configures a logger built by New or NewSugared.
type Option func(*options) error

// WithLevel sets the minimum level to log. The default is zapcore.InfoLevel.
func WithLevel(level zapcore.Level) Option {
	return func(o *options) error {
		o.level = level
		return nil
	}
}

// WithFormat sets the output encoding. By default it is Console in
// development mode and JSON otherwise.
func WithFormat(format Format) Option {
	return func(o *options) error {
		if format != JSON && format != Console {
			return fmt.Errorf("rabbitlog: invalid format %q: want %q or %q", format, JSON, Console)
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

	var zcfg zap.Config
	if o.development {
		zcfg = zap.NewDevelopmentConfig()
	} else {
		zcfg = zap.NewProductionConfig()
	}
	zcfg.Level = zap.NewAtomicLevelAt(o.level)

	switch o.format {
	case "":
		// Keep the encoding chosen by development mode.
	case JSON:
		zcfg.Encoding = "json"
		zcfg.EncoderConfig = zap.NewProductionEncoderConfig()
	case Console:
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
