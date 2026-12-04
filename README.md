# rabbitlog

A small wrapper around [uber-go/zap](https://github.com/uber-go/zap).

```go
log, err := rabbitlog.New(rabbitlog.Config{Level: "info"})
if err != nil {
    return err
}
defer log.Sync()

log.Info("started", zap.String("addr", ":8080"))
```

- `Config.Level`: `debug`, `info` (default), `warn` or `error`.
- `Config.Development`: zap development mode; console output unless `Format` is set.
- `Config.Format`: `json` or `console`. Defaults to `console` in development, else `json`.
- `Config.Output`: `stdout`, `stderr` (default) or a file path.
- `Config.Fields`: fields attached to every entry, e.g. `map[string]any{"service": "api"}`.
- `Config.Name`: logger name added to every entry (the `logger` field in JSON output).
- `Config.DisableStacktrace`: turn off stack traces on error entries.
- `WithContext` / `FromContext` carry a logger (e.g. with a request ID) through a `context.Context`. `FromContext` returns a no-op logger if none is set.
- `L()` / `S()` return the global logger (no-op until `ReplaceGlobals(l)` is called, which returns a restore func).
- `ConfigFromEnv()` reads `LOG_LEVEL`, `LOG_FORMAT` and `LOG_OUTPUT`. Unset values fall back to the defaults above.
- `NewObserved(level)` returns a logger and its recorded entries, for asserting on logs in tests.
- `NewSugared` returns a `*zap.SugaredLogger` instead.

## Example: a named service logger

```go
log, err := rabbitlog.New(rabbitlog.Config{
    Level:  "debug",
    Output: "stdout",
    Name:   "api",
    Fields: map[string]any{"service": "orders", "version": "1.4.0"},
})
if err != nil {
    return err
}
defer log.Sync()

log.Info("listening") // {"level":"info",...,"logger":"api","msg":"listening","service":"orders","version":"1.4.0"}
```

## Test

```sh
go test ./...
```
