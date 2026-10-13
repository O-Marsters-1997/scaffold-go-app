---
name: new-handler
description: Add an HTTP handler to demo. Use when adding a route or endpoint.
---

# New handler

1. Load `go-idiomatic` and `go-testing`.
2. Write a failing `httptest` test against `server.Routes()` in `internal/server`.
3. Add the handler and register it in `Routes()` with a method-qualified pattern.
4. `just test`.
