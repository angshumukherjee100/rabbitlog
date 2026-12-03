package rabbitlog

import "os"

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
			if err := WithLevel(v)(o); err != nil {
				return err
			}
		}
		if v := os.Getenv(EnvFormat); v != "" {
			if err := WithFormat(v)(o); err != nil {
				return err
			}
		}
		if v := os.Getenv(EnvOutput); v != "" {
			if err := WithOutput(v)(o); err != nil {
				return err
			}
		}
		return nil
	}
}
