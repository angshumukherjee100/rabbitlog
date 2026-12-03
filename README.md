# rabbitlog

A small wrapper around [uber-go/zap](https://github.com/uber-go/zap).

```sh
go get github.com/angshumukherjee100/rabbitlog/v2
```

```go
import "github.com/angshumukherjee100/rabbitlog/v2"
```

```go
log, err := rabbitlog.New(
    rabbitlog.WithLevel(zapcore.InfoLevel),
    rabbitlog.WithOutput("stdout"),
)
if err != nil {
    return err
}
defer log.Sync()

log.Info("started", zap.String("addr", ":8080"))
```

Options are applied in order, so later ones override earlier ones.

- `WithLevel(zapcore.Level)`: defaults to `zapcore.InfoLevel`.
- `WithDevelopment`: zap development mode; console output unless a format is set.
- `WithFormat(Format)`: `rabbitlog.JSON` or `rabbitlog.Console`. Defaults to `Console` in development, else `JSON`.
- `WithOutput`: `stdout`, `stderr` (default) or a file path.
- `NewContext` / `FromContext` carry a logger (e.g. with a request ID) through a `context.Context`. `FromContext` falls back to the global logger `L()` if none is set.
- `L()` / `S()` return the global logger (no-op until `ReplaceGlobals(l)` is called, which returns a restore func).
- `WithEnv()` applies `LOG_LEVEL`, `LOG_FORMAT` and `LOG_OUTPUT`. Unset variables are ignored, so put it before any explicit overrides.
- `rabbitlogtest.NewObserved(level)` (subpackage `.../v2/rabbitlogtest`) returns a logger and its recorded entries, for asserting on logs in tests.
- `NewSugared` returns a `*zap.SugaredLogger` instead.

## Test

```sh
go test ./...
```
