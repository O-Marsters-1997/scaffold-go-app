# Go service

`cmd/<bin>/main.go` stays thin: it sets up slog and `signal.NotifyContext`, then calls
`run(ctx) error`, which serves `internal/server`.

## Run

`just run` serves on `:8080`; set `ADDR` to change it. `GET /healthz` returns `ok`.

## Handlers

Register routes in `server.Routes()` using method-qualified `http.ServeMux` patterns
(`GET /things/{id}`). Test handlers through `Routes()` with `httptest`. Use the `new-handler`
project skill when adding one.

## Shutdown

`server.Run` stops accepting on context cancel and drains in-flight requests for up to ten seconds.
