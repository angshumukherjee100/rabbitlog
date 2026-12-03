package rabbitlog

import "go.uber.org/zap"

// L returns the global logger. Until ReplaceGlobals is called it is a no-op
// logger.
func L() *zap.Logger {
	return zap.L()
}

// S returns the global sugared logger.
func S() *zap.SugaredLogger {
	return zap.S()
}

// ReplaceGlobals makes l the global logger returned by L and S. It returns a
// function that restores the previous global logger.
func ReplaceGlobals(l *zap.Logger) (restore func()) {
	return zap.ReplaceGlobals(l)
}
