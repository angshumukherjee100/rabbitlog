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
- `Config.Development`: console output instead of JSON.
- `NewSugared` returns a `*zap.SugaredLogger` instead.

## Test

```sh
go test ./...
```
