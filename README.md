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
- `NewSugared` returns a `*zap.SugaredLogger` instead.

## Test

```sh
go test ./...
```
