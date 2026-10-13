# scaff

*Start every Go project from the same setup instead of copying the last one and letting it drift.*

`scaff` builds a new project from layers in a catalog. Each layer adds one part of the setup: Go tooling, a CLI, an HTTP service, Postgres, a web frontend. Each layer brings its own justfile recipes, CI workflow and agent docs. Presets bundle common layer sets. A command line, `--set` flags or an interactive form supply the answers each layer needs. It writes the result into a new directory and records what it applied in `.scaffold.yaml`, so you can add layers later.

## Prerequisites

- Go 1.26+
- git
- Node.js (`scaff` runs `npx skills add` to install Claude Code skills into the new project)
- For the generated projects: [just](https://github.com/casey/just), Docker (lint and Postgres), and [bun](https://bun.sh) for the web layers

## Installation

```sh
go install github.com/O-Marsters-1997/scaffold-go-app/cmd/scaff@latest
```

## Usage

Create a project from a preset, then run its checks:

```sh
scaff new mytool --preset cli
cd mytool
just ci
```

Or compose layers yourself. `scaff` adds the layers they require, and `--set` answers their questions without prompting:

```sh
scaff new myapp --layer go/service --layer go/postgres --set bin=myappd
```

Run `scaff new myapp` with no preset or layers to pick them in an interactive form.

To add a layer to an existing project, run this from its root:

```sh
scaff add web/islands
```

### Presets and layers

| Preset      | Layers                                         | Gives you                                             |
|-------------|------------------------------------------------|-------------------------------------------------------|
| `cli`       | base, go, go/cli                               | Go CLI with goreleaser and Homebrew release            |
| `service`   | base, go, go/service, go/postgres, web/islands | Go service, Postgres, Go templates with Solid islands |
| `fullstack` | base, go, go/service, go/postgres, web/spa     | Go service, Postgres, React SPA                       |

`scaff list` prints every layer with its requirements, and every preset with its layers.

### Commands

| Command             | Flags                                                                        |
|---------------------|------------------------------------------------------------------------------|
| `scaff new <name>`  | `--preset NAME`, `--layer NAME` (repeatable), `--set KEY=VALUE` (repeatable) |
| `scaff add <layer>` | `--set KEY=VALUE` (repeatable)                                               |
| `scaff list`        |                                                                              |

Global flags: `--catalog DIR` reads layers from a local directory instead of the catalog built into the binary, and `-v` logs debug output to stderr.

`new` refuses to write into a directory that isn't empty. It also refuses if two layers write the same file, unless one of them appends to it.

## Development

```sh
just test       # unit tests
just test-e2e   # testscript and golden-tree tests against the built binary
```

The catalog lives in `catalog/` and is embedded at build time. The file rules for layers (`.tmpl`, `.append`, executable scripts) are in [docs/adr/0001-layers-and-file-rules.md](docs/adr/0001-layers-and-file-rules.md).
