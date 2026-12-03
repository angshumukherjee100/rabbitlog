package rabbitlog

import (
	"fmt"
	"os"

	"go.uber.org/zap/zapcore"
)

// Environment variables read by WithEnv.
const (
	EnvLevel  = "LOG_LEVEL"
	EnvFormat = "LOG_FORMAT"
	EnvOutput = "LOG_OUTPUT"
)

// WithEnv applies the LOG_LEVEL, LOG_FORMAT and LOG_OUTPUT environment
// variables. Variables that are unset or empty are ignored, so they do not
// override earlier options. An invalid value makes New return an error.
func WithEnv() Option {
	return func(o *options) error {
		if v := os.Getenv(EnvLevel); v != "" {
			var l zapcore.Level
			if err := l.UnmarshalText([]byte(v)); err != nil {
				return fmt.Errorf("rabbitlog: invalid %s %q: %w", EnvLevel, v, err)
			}
			o.level = l
		}
		if v := os.Getenv(EnvFormat); v != "" {
			if err := WithFormat(Format(v))(o); err != nil {
				return fmt.Errorf("%s: %w", EnvFormat, err)
			}
		}
		if v := os.Getenv(EnvOutput); v != "" {
			o.output = v
		}
		return nil
	}
}
