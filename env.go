package rabbitlog

import "os"

// Environment variables read by ConfigFromEnv.
const (
	EnvLevel  = "LOG_LEVEL"
	EnvFormat = "LOG_FORMAT"
	EnvOutput = "LOG_OUTPUT"
)

// ConfigFromEnv returns a Config populated from the LOG_LEVEL, LOG_FORMAT and
// LOG_OUTPUT environment variables. Unset variables leave the corresponding
// field empty, so New applies its own defaults.
func ConfigFromEnv() Config {
	return Config{
		Level:  os.Getenv(EnvLevel),
		Format: os.Getenv(EnvFormat),
		Output: os.Getenv(EnvOutput),
	}
}
