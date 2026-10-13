# Web SPA

React, Vite, Tailwind v4 and TypeScript under `web/`, a Bun workspace rooted at `package.json`.
Bun is the only package manager; its version is pinned in the root `packageManager`.

## Run

`just web-dev` starts Vite on `:5173` and proxies `/api` to the Go server on `:8080` (`just run`).

## One binary

`just web-build` writes `web/dist`, which `web/embed.go` embeds. `internal/server/spa.go` mounts
it on `GET /`: files are served as-is and unknown extensionless paths fall back to `index.html`.
Register API routes under `/api/` in `server.Routes()`; more specific patterns beat the SPA.

## Checks

`just web-ci` runs install, `biome check`, `tsc --noEmit` and the Vite build.

Design intent lives in `DESIGN.md` and `PRODUCT.md`.
