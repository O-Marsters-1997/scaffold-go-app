# Plan: Layered project scaffolder

> Source: docs/prds/layered-project-scaffolder.md
> Label: project:layered-project-scaffolder
> Feature branch: feature/layered-project-scaffolder

`scaff` is a urfave/cli v3 binary that applies layers from an embedded catalog onto a directory.
`internal/catalog` loads and resolves layers, `internal/render` turns them into writes, and
`internal/scaffold` runs a whole `new` or `add`. The entrypoint in `cmd/scaff` matches treepad's.

Definitions are frozen once tickets are cut: changing one is a `contract-change` issue that blocks
dependent work, never a quiet edit.

## Phases

1. [CLI tools](#phase-1-cli-tools)
2. [Services and full stacks](#phase-2-services-and-full-stacks)
3. [Guided setup](#phase-3-guided-setup)
4. [Grow an existing project](#phase-4-grow-an-existing-project)

## Phase 1: CLI tools

Journeys: J1, J5, J6, J8

**Glossary**

- **Catalog**: the set of Layers plus the Presets, read from an `fs.FS`. It is embedded by default,
  and `--catalog` reads it from a directory. Its Ref is the commit it came from.
- **Layer**: a catalog folder with a `layer.yaml` and a `files/` tree. Its path is its place in the
  hierarchy (`go/cli`). A folder with no `layer.yaml` (`web`, `infra`) is only a namespace.
- **Question**: a value a Layer's templates need. An Answer is given by `--set` or the Question's
  default.
- **Preset**: a named list of Layers.
- **Write**: one file operation produced by rendering, either create or append.
- **Library skill**: a skill from my-claude-code that a Layer names under `skills:`.
- **Answers file**: `.scaffold.yaml` in the generated repo. It records what was applied and with
  which Answers.

**New**

```text
// internal/commands (urfave/cli v3)
scaff [--verbose] [--catalog DIR]
  new <name> --preset P [--set KEY=VALUE]...
  list
```

```yaml
# catalog/presets.yaml
cli:
  description: Go CLI with goreleaser and Homebrew release
  layers: [base, go, go/cli]
```

```yaml
# catalog/layers/<path>/layer.yaml
requires: [<layer path>]
questions:
  - name: <key>
    prompt: <text>
    kind: string | bool | choice
    default: <value, rendered with [[ ]]>
    choices: [<value>]
skills: [<library skill name>]
post: [<shell command run in the target dir>]
```

```yaml
# catalog/layers/base/layer.yaml
post: [git init]

# catalog/layers/go/layer.yaml
requires: [base]
questions:
  - {name: module, prompt: Go module path, kind: string, default: "github.com/O-Marsters-1997/[[ .Name ]]"}
skills: [go-idiomatic, go-testing]
post: [go mod tidy]

# catalog/layers/go/cli/layer.yaml
requires: [go]
questions:
  - {name: bin, prompt: Binary name, kind: string, default: "[[ .Name ]]"}
```

```go
// embed.go
package scaff

//go:embed all:catalog
var Catalog embed.FS
```

```go
// internal/catalog/catalog.go
type Catalog struct {
	Ref     string
	Layers  map[string]Layer
	Presets map[string]Preset
}

type Layer struct {
	Path      string
	Requires  []string
	Questions []Question
	Skills    []string
	Post      []string
	Files     fs.FS
}

type QuestionKind string

const (
	KindString QuestionKind = "string"
	KindBool   QuestionKind = "bool"
	KindChoice QuestionKind = "choice"
)

type Question struct {
	Name    string       `yaml:"name"`
	Prompt  string       `yaml:"prompt"`
	Kind    QuestionKind `yaml:"kind"`
	Default string       `yaml:"default"`
	Choices []string     `yaml:"choices"`
}

type Preset struct {
	Name        string
	Description string
	Layers      []string
}

var (
	ErrUnknownLayer  = errors.New("unknown layer")
	ErrUnknownPreset = errors.New("unknown preset")
	ErrRequiresCycle = errors.New("layer requires form a cycle")
)

func Load(fsys fs.FS, ref string) (*Catalog, error)

// Resolve returns the named layers and everything they require, parents first.
func (c *Catalog) Resolve(names []string) ([]Layer, error)
```

```go
// internal/render/render.go
type Data struct {
	Name    string
	Answers map[string]any
	Layers  []string
}

type Op string

const (
	OpCreate Op = "create"
	OpAppend Op = "append"
)

type Write struct {
	Path    string
	Op      Op
	Layer   string
	Mode    fs.FileMode
	Content []byte
}

// ConflictError reports a non-append file that already exists on disk (Owner empty)
// or that an earlier layer in the same run also writes (Owner set).
type ConflictError struct {
	Path  string
	Layer string
	Owner string
}

func Plan(target fs.FS, layers []catalog.Layer, data Data) ([]Write, error)
func Apply(dir string, writes []Write) error
```

```go
// internal/scaffold/scaffold.go
const (
	LibrarySource   = "O-Marsters-1997/my-claude-code"
	AnswersFileName = ".scaffold.yaml"
)

type Runner interface {
	Run(ctx context.Context, dir string, argv ...string) error
}

type Request struct {
	Dir     string
	Name    string
	Layers  []string
	Answers map[string]string
}

type Scaffolder struct {
	Catalog *catalog.Catalog
	Runner  Runner
}

type AnswersFile struct {
	Catalog string         `yaml:"catalog"`
	Layers  []string       `yaml:"layers"`
	Answers map[string]any `yaml:"answers"`
	Skills  []string       `yaml:"skills"`
}

type MissingAnswerError struct {
	Layer    string
	Question string
}

var ErrTargetNotEmpty = errors.New("target directory is not empty")

func (s *Scaffolder) New(ctx context.Context, req Request) (AnswersFile, error)
```

## Phase 2: Services and full stacks

Journeys: J2, J3

**Glossary**

- **Project skill**: a templated `SKILL.md` stub that a Layer ships under `.claude/skills/`, with a
  matching `.gitignore` whitelist line. The project then grows it.

**New**

```yaml
# catalog/layers/go/service/layer.yaml
requires: [go]
questions:
  - {name: bin, prompt: Server binary name, kind: string, default: "[[ .Name ]]"}

# catalog/layers/infra/postgres/layer.yaml
requires: [base]
questions:
  - {name: db_name, prompt: Database name, kind: string, default: "[[ .Name ]]"}

# catalog/layers/go/postgres/layer.yaml
requires: [go, infra/postgres]
skills: [postgres-best-practices]

# catalog/layers/web/islands/layer.yaml
requires: [go/service]
skills: [frontend-best-practices, htmx-go-templates]
post: [bun install]

# catalog/layers/web/spa/layer.yaml
requires: [go/service]
skills: [frontend-best-practices, tailwind-shadcn]
post: [bun install]
```

**Modified**

```text
// internal/commands (urfave/cli v3)
scaff [--verbose] [--catalog DIR]
  new <name> [--preset P] [--layer L]... [--set KEY=VALUE]...
  list
```

```yaml
# catalog/presets.yaml
cli:
  description: Go CLI with goreleaser and Homebrew release
  layers: [base, go, go/cli]
service:
  description: Go service with Postgres and Go-template pages with Solid islands
  layers: [base, go, go/service, go/postgres, web/islands]
fullstack:
  description: Go service with Postgres and a React SPA
  layers: [base, go, go/service, go/postgres, web/spa]
```

## Phase 3: Guided setup

Journeys: J4

**New**

```go
// internal/form/form.go
type Form struct {
	Accessible bool
}

var _ scaffold.Asker = (*Form)(nil)
```

**Modified**

```go
// internal/scaffold/scaffold.go
type Asker interface {
	ChooseLayers(ctx context.Context, c *catalog.Catalog) ([]string, error)
	Ask(ctx context.Context, layer string, qs []catalog.Question) (map[string]string, error)
}

type Scaffolder struct {
	Catalog *catalog.Catalog
	Runner  Runner
	Asker   Asker
}

var ErrNoLayers = errors.New("no preset or layers given")
```

```text
// internal/commands (urfave/cli v3)
scaff [--verbose] [--catalog DIR]
  new <name> [--preset P] [--layer L]... [--set KEY=VALUE]...   (neither flag on a TTY → form)
  list
```

## Phase 4: Grow an existing project

Journeys: J7

**Modified**

```go
// internal/scaffold/scaffold.go
var ErrNotScaffolded = errors.New("no .scaffold.yaml in directory")

func ReadAnswersFile(dir string) (AnswersFile, error)

func (s *Scaffolder) Add(ctx context.Context, dir, layer string, answers map[string]string) (AnswersFile, error)
```

```text
// internal/commands (urfave/cli v3)
scaff [--verbose] [--catalog DIR]
  new <name> [--preset P] [--layer L]... [--set KEY=VALUE]...
  add <layer> [--set KEY=VALUE]...
  list
```

## Notes

- `cmd/scaff/main.go` follows treepad's: `Version`/`Commit`/`Date` set by ldflags, slog level from
  `--verbose` in `Before`, `signal.NotifyContext`, `commands.Router()`, and a `register_e2e.go`
  build-tag seam. The embedded catalog's Ref is the build's `Commit`. With `--catalog`, the Ref is
  that directory's `git rev-parse HEAD`, or `local`.
- `New` and `Add` share one path: resolve → answer → `render.Plan` → `render.Apply` → one
  `npx skills add` from `LibrarySource` naming the deduped skills → each layer's `post` in resolve
  order → write `AnswersFile`. `Plan` is pure, so a `ConflictError` means nothing is written.
- `Add` resolves the layer, drops layers already in `AnswersFile.Layers`, keeps recorded Answers,
  and asks only the new Questions.
- File rules: `.tmpl` is the outer suffix (`AGENTS.md.append.tmpl` renders, then appends). Paths
  render with `[[ ]]` too (`cmd/[[ .Answers.bin ]]/main.go.tmpl`). `embed.FS` drops file modes, so a file
  whose content starts with `#!` is written as 0755.
- Only `base` ships `.claude/settings.json`, and conflict detection enforces that. Other layers add
  hooks under `.claude/hooks/<event>.d/`. `render` touches the target only in `Apply`, and `catalog`
  never reads it.
- Each preset's golden testscript snapshot, its `just ci` run and the agent setup check (lock
  entries resolve, the gitignore whitelist matches the project skill dirs, `CLAUDE.md` is
  `@AGENTS.md`) are test code under `testdata/` and `e2e/`. They add no product definitions.
