# Changelog

## Unreleased

### Added
- `Config.Output`: choose `stdout`, `stderr` or a file path.
- `Config.Format`: `json` or `console`, independent of `Development`.
- `Config.Fields`: fields attached to every log entry.
- `Config.Name`: logger name added to every entry.
- `Config.DisableStacktrace`: turn off stack traces on error entries.
- `WithContext` / `FromContext` for request-scoped loggers.
- `L()`, `S()` and `ReplaceGlobals` for a global logger.
- `ConfigFromEnv()` reading `LOG_LEVEL`, `LOG_FORMAT` and `LOG_OUTPUT`.
- `NewObserved` test helper.

### Notes
- `Config` holds a map (`Fields`), so it is no longer comparable with `==`.
