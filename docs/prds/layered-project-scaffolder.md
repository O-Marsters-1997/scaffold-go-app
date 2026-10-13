# PRD: scaff, a layered project scaffolder

## Problem

The project setup for job-scraper, command-center and treepad (code layout, justfile, linting, CI,
Postgres wiring, web tooling and the Claude agent config) was copied between the repos by hand, and
the copies have drifted.

## Journeys

### J1. Start a CLI tool

Surface: CLI

1. Run `scaff new mytool --preset cli`.
2. Open `mytool/`. It has a thin `cmd/mytool/main.go`, `internal/`, a justfile, golangci config,
   CI and release workflows, goreleaser config, `AGENTS.md`, `CLAUDE.md`, `.claude/` and
   `.scaffold.yaml`.
3. Run `just ci`.

→ `just ci` passes in the fresh repo, and its setup matches treepad's except where treepad has
drifted.

### J2. Start a web service with a database

Surface: CLI

1. Run `scaff new myapp --preset service` (Go templates with Solid islands) or `--preset fullstack`
   (React SPA).
2. Run `just` recipes to start Postgres in compose, run migrations and generate sqlc code.
3. Run `just ci`.

→ `just ci` passes against a real Postgres. The repo has the `new-handler` and `schema-change`
project skills, plus `solid-islands` for the service preset.

### J3. Compose my own stack from layers

Surface: CLI

1. Run `scaff new myapp --layer go/service --layer go/postgres`.
2. scaff adds the layers they require (`base`, `go`, `infra/postgres`) and asks only the questions
   those layers declare.
3. Open `.scaffold.yaml`.

→ `.scaffold.yaml` lists every applied layer, including the ones pulled in, plus the catalog commit
and the answers given. The repo passes `just ci`.

### J4. Choose layers without remembering their names

Surface: CLI

1. Run `scaff new myapp` with no preset or layer flags.
2. Pick a preset or individual layers in an interactive form, then answer the layers' questions.

→ The repo is the same as the one the equivalent flags would produce, and `.scaffold.yaml` records
those choices.

### J5. See what the catalog offers

Surface: CLI

1. Run `scaff list`.

→ Every layer is listed with what it requires, and every preset with the layers it expands to.

### J6. Pick up a generated repo as an agent

Surface: CLI (an agent working in the repo)

1. Open the repo. `CLAUDE.md` is `@AGENTS.md`, so the agent loads `AGENTS.md`, which covers each
   applied layer.
2. Find the library skills for the chosen layers (for example `go-idiomatic`, `go-testing` and
   `postgres-best-practices`) installed from my-claude-code and pinned in the committed
   `skills-lock.json`.
3. Find the project skill stubs the layers shipped under `.claude/skills/`, and the team hooks
   wired through `.claude/settings.json`.

→ The agent setup check passes: every lock entry resolves, the gitignore whitelist matches the
skill directories, and `CLAUDE.md` is `@AGENTS.md`. A fresh clone has no dangling skill symlinks.

### J7. Add a layer to an existing project

Surface: CLI

1. In a repo scaff generated, run `scaff add infra/postgres`.
2. If a file the layer would write already exists (and is not an `.append`), scaff stops with an
   error naming the file, and nothing is written.
3. Otherwise the layer's files, justfile import, CI workflow, AGENTS.md content and skills are added.

→ `.scaffold.yaml` lists the new layer, `skills-lock.json` includes its skills, and `just ci`
passes.

### J8. Add a layer or language to the catalog

Surface: CLI (the catalog author)

1. Create a folder in a catalog checkout, such as `python/` or `go/service/grpc/`, containing a
   `layer.yaml` and its files.
2. Run `scaff list --catalog ./catalog`, then `scaff new x --catalog ./catalog --layer python`.

→ The new layer is listed and applies with no change to scaff's Go code.

## Delivery slices

1. **CLI tools** — scaff generates a CLI repo equivalent to treepad's with a working agent setup.
   The catalog can be listed and extended locally. Layers: `base`, `go`, `go/cli`. Journeys: J1, J5,
   J6, J8
2. **Services and full stacks** — scaff generates database-backed services in both web variants and
   composes arbitrary layer sets. Layers: `go/service`, `infra/postgres`, `go/postgres`,
   `web/islands`, `web/spa`. Journeys: J2, J3
3. **Guided setup** — `scaff new` with no flags walks the user through choosing layers. Journeys: J4
4. **Grow an existing project** — `scaff add` applies one layer to a repo scaff generated.
   Journeys: J7

## Why

Each new repo starts by copying the last one and fixing whatever got missed. The three repos already
disagree on things that should be identical. Only job-scraper commits `skills-lock.json`, so a fresh
clone of command-center has dangling skill symlinks. Treepad's `CLAUDE.md` isn't `@AGENTS.md`. The
push-to-main and CI-red guards exist only in job-scraper's local settings. The casing of `Justfile`
also differs between repos. golangci-lint is pinned in one repo and `:latest` in another, and sqlc
reads `schema.sql` in one repo and the migrations in another. Generating repos from one catalog
fixes these once, and new repos stop inheriting them.

No existing tool fits. go-blueprint has the experience we want, but it is Go-only and compiles its
templates into the binary. boilerplate and hay-kot/scaffold are template engines with no layer
hierarchy. Copier has the only mature updater but no composition model. None combines layers, a
requires resolver and agent config.

## Goal

One command produces a repo that passes `just ci` and the agent setup check on its first run, for
every preset. The `cli` preset reproduces treepad's setup, minus treepad's drift. Adding a language
such as Python, or a variant such as `go/service/grpc`, means adding catalog folders, not changing
scaff. The tool is written in Go, but its output is language-agnostic.

## Concepts

A **layer** is a folder in the catalog that scaff applies onto a target directory. It covers one
concern end to end: code, tooling and agent config. Its path is its place in the hierarchy (`go` →
`go/service` → `go/service/grpc`). Language-neutral concerns get their own top-level layers
(`infra/postgres`), and the wiring for a language sits under that language (`go/postgres`, later
`python/postgres`). `scaff new` applies layers to an empty directory, and `scaff add` applies one
layer to an existing project through the same code path.

A layer's **manifest**, `layer.yaml`, declares `requires` (layers it pulls in, usually its parent),
`questions` (answers its templates use), `skills` (library skills it needs) and `post` (commands to
run after applying).

Files follow four rules, and there is no merge engine. A `*.tmpl` file is rendered with `[[ ]]`
delimiters so that justfiles, GitHub Actions and skills can keep their own `{{ }}`. A `*.append`
file is appended to its target, which is created if missing. This is how AGENTS.md content,
`.gitignore` whitelist lines and `.env.example` entries accumulate. Any other file whose target
already exists is an error. `skills` is the only field aggregated across layers: scaff dedupes it,
installs the skills and commits the `skills-lock.json`.

Shared files use fragment conventions instead of merging. The justfile is assembled from
`import? 'just/<layer>.just'` lines, and each layer brings its own CI workflow. Only `base` writes
`.claude/settings.json`, which holds one hook calling `.claude/hooks/run.sh <event>`. That script
runs whatever layers have put in `.claude/hooks/<event>.d/`.

**Library skills** come from my-claude-code, the source of truth for the shared skill library.
scaff installs the skills that the chosen layers name from it and pins them in `skills-lock.json`.
Third-party skills are installed globally on the user's machine and are not scaff's concern.
**Project skills** are templated stubs that a layer ships into `.claude/skills/` (`go/service` →
`new-handler`, `go/postgres` → `schema-change`, `web/islands` → `solid-islands`). Each project then
grows its own.

The **catalog** is the set of layers plus the presets, read as an `fs.FS`. It is embedded in the
binary by default, and `--catalog ./dir` points at a local checkout during development. A
**preset** names a layer set: `cli` = base + go + go/cli; `service` = base + go + go/service +
go/postgres + web/islands; `fullstack` = base + go + go/service + go/postgres + web/spa.

The **answers file**, `.scaffold.yaml`, records the applied layers, the catalog commit, the answers
and the installed skills. It is what makes `add`, and a later `update`, possible.

What each layer encodes is distilled from the three repos. Go code uses Go 1.26 and a thin
`main.go` built on `signal.NotifyContext` and `run(ctx) error`, with everything in `internal/`,
slog and go-cmp. Linting uses golangci-lint v2 with the shared linter set run in Docker at a pinned
version. CI runs test with `-race`, e2e, lint, build on Ubuntu and macOS, a tidy diff and a
generated-code drift check, and e2e tests use testscript. Postgres uses postgres:17 in compose with
a healthcheck, plus goose, sqlc and pgx, and tests run against a real database. Web uses bun, vite,
Tailwind v4, Biome and TypeScript. CLI releases use urfave/cli v3, goreleaser and Homebrew.

## Out of scope

scaff never generates `settings.local.json` or anything under `~/.claude`. The machine-wide config
stays with my-claude-code's `setup.sh`. v1 has no layer conflicts or capability declarations, no
structured merging of YAML, JSON or TOML, no remote or versioned catalogs, no `update` with a
three-way merge, no pre-render hooks, no `doctor` command and no skills registry. Python and other
languages come later, as catalog additions.

## Open questions

**How does each layer contribute agent docs?** Resolved: each layer ships
`docs/agents/<layer>.md` and appends one index line to `AGENTS.md`, which `base` writes. The files
stay small, and the order of appends barely matters.

**Does `.treepad.toml` stay base-only?** Resolved: yes. Only `base` writes it, with a generic sync
list (`.env*`, `.claude/settings.local.json`, `.agents/`), and no layer touches it.

**Where does the catalog live?** Resolved: in this repo under `catalog/`, embedded at build time.
`--catalog <dir>` remains the seam for moving it to its own repo later.

**Should the skill library be consolidated before building?** Resolved: no. my-claude-code is the
source of truth, and scaff installs the relevant skills from it based on the chosen layers.
Third-party skills are already installed globally and are ignored.

**What is the binary called?** Resolved: `scaff`, in the `scaffold-go-app` repo.
