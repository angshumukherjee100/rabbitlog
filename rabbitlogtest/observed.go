// Package rabbitlogtest provides helpers for testing code that logs with
// rabbitlog. It is kept separate so production binaries do not link it.
package rabbitlogtest

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// NewObserved returns a logger that records entries at or above level in
// memory, along with the recorded logs. It is intended for tests that need to
// assert on what was logged.
func NewObserved(level zapcore.Level) (*zap.Logger, *observer.ObservedLogs) {
	core, logs := observer.New(level)
	return zap.New(core), logs
}
