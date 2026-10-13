# 0001 Layers and file rules

Status: accepted

## Context

`scaff` generates a project by composing layers. Each layer is a directory of files plus a
manifest, and several layers contribute to the same project, so the rules for how a layer's files
land in the target must be fixed up front.

## Decision

### Layer model

A layer is `catalog/layers/<name>/` with a `layer.yaml` manifest and a `files/` tree. `base` is
always present. Other layers (`go`, `go/cli`, ...) add files and extend shared ones. Only `base`
ships `.claude/settings.json`; other layers add hooks as scripts under
`.claude/hooks/<event>.d/`, which `.claude/hooks/run.sh <event>` runs in order.

### File rules

1. `*.tmpl` renders with `[[ ]]` delimiters. Paths render with `[[ ]]` too.
2. `*.append` appends its content to the file of the same name instead of replacing it.
3. `.tmpl` is the outer suffix: `AGENTS.md.append.tmpl` renders, then appends.
4. A file whose content starts with `#!` is written 0755, because `embed.FS` drops file modes.

### Agent docs

`AGENTS.md` is the source of agent guidance and `CLAUDE.md` is exactly `@AGENTS.md`. Each layer
ships `docs/agents/<layer>.md` and appends one index line to `AGENTS.md` through
`AGENTS.md.append`. `base` ships `docs/agents/base.md` the same way; its own index line sits in
`AGENTS.md.tmpl`, since there is nothing earlier to append to.

### `.treepad.toml`

`.treepad.toml` belongs to `base` alone, with a generic sync list (`.env*`,
`.claude/settings.local.json`, `.agents/`). No other layer touches it.

## Consequences

- Layers compose without editing each other's files, apart from `.append` targets.
- Conflict detection can reject any layer other than `base` that ships `.claude/settings.json`.
- `settings.local.json` is never shipped.
- The catalog embed must use the `all:` prefix, or `embed.FS` drops dotfiles (`.gitignore`,
  `.treepad.toml`, `.claude/**`).
