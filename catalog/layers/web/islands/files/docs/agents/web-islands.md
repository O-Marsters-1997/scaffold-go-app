# Web islands

Go renders pages from `internal/web/*.gohtml`; an island is a Solid custom element (`x-*`) placed
in a template with fallback text and a `<script type="module">` for its bundle. `web.Mount`
registers the routes through `server.mounts`.

## Toolchain

bun only, pinned by `packageManager` in `package.json`. Never npm, pnpm or yarn. Sources live in
`web/src`; vite writes bundles and tailwind writes `app.css` into `internal/web/assets/dist`,
which the Go binary embeds. `dist` is git-ignored, so run `just assets` before `go build` for the
island to hydrate.

## Checks

`just web-ci` runs biome, the tailwind and vite build, and `bun test`. Use the `solid-islands`
project skill when adding an island, with `DESIGN.md` and `PRODUCT.md` for look and intent.
