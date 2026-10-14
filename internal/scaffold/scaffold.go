package scaffold

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"text/template"

	"gopkg.in/yaml.v3"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/brief"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/render"
)

const (
	LibrarySource   = "O-Marsters-1997/my-claude-code"
	AnswersFileName = ".scaffold.yaml"

	leftDelim  = "[["
	rightDelim = "]]"
	modeAnswer = 0o644
	modeDir    = 0o755
)

type Runner interface {
	Run(ctx context.Context, dir string, argv ...string) error
}

type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, dir string, argv ...string) error {
	if len(argv) == 0 {
		return errors.New("empty command")
	}
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

type Request struct {
	Dir     string
	Name    string
	About   string
	Layers  []string
	Answers map[string]string
}

type Asker interface {
	AskAbout(ctx context.Context) (string, error)
	ChooseLayers(ctx context.Context, c *catalog.Catalog) ([]string, error)
	Ask(ctx context.Context, layer string, qs []catalog.Question) (map[string]string, error)
}

type Scaffolder struct {
	Catalog *catalog.Catalog
	Runner  Runner
	Asker   Asker
}

type AnswersFile struct {
	Catalog string         `yaml:"catalog"`
	About   string         `yaml:"about,omitempty"`
	Layers  []string       `yaml:"layers"`
	Answers map[string]any `yaml:"answers"`
	Skills  []string       `yaml:"skills"`
}

type MissingAnswerError struct {
	Layer    string
	Question string
}

func (e MissingAnswerError) Error() string {
	return fmt.Sprintf("layer %s: question %q has no answer and no default; pass --set %s=VALUE", e.Layer, e.Question, e.Question)
}

var (
	ErrTargetNotEmpty = errors.New("target directory is not empty")
	ErrNoAbout        = errors.New("new needs a purpose; pass --about TEXT")
	ErrNoLayers       = errors.New("new needs --preset or at least one --layer")
	ErrNotScaffolded  = errors.New("no .scaffold.yaml in directory")
)

func (s *Scaffolder) New(ctx context.Context, req Request) (AnswersFile, error) {
	about := strings.TrimSpace(req.About)
	if about == "" {
		return AnswersFile{}, ErrNoAbout
	}
	if err := ensureEmpty(req.Dir); err != nil {
		return AnswersFile{}, err
	}
	requested := req.Layers
	if len(requested) == 0 {
		if s.Asker == nil {
			return AnswersFile{}, ErrNoLayers
		}
		var err error
		requested, err = s.Asker.ChooseLayers(ctx, s.Catalog)
		if err != nil {
			return AnswersFile{}, fmt.Errorf("choose layers: %w", err)
		}
	}
	layers, err := s.Catalog.Resolve(requested)
	if err != nil {
		return AnswersFile{}, fmt.Errorf("resolve layers: %w", err)
	}
	names := make([]string, len(layers))
	for i, l := range layers {
		names[i] = l.Path
	}

	af, err := s.apply(ctx, req.Dir, req.Name, layers, names, AnswersFile{About: about}, req.Answers)
	if err != nil {
		return AnswersFile{}, err
	}
	b, err := buildBrief(req.Name, layers, af.Layers, af)
	if err != nil {
		return AnswersFile{}, err
	}
	if err := brief.Write(req.Dir, b); err != nil {
		return AnswersFile{}, fmt.Errorf("write brief: %w", err)
	}
	return af, nil
}

func buildBrief(name string, layers []catalog.Layer, briefLayers []string, af AnswersFile) (brief.Brief, error) {
	data := render.Data{Name: name, About: af.About, Answers: af.Answers, Layers: af.Layers}
	b := brief.Brief{About: af.About, Layers: briefLayers}
	for _, l := range layers {
		if len(l.Examples) == 0 {
			continue
		}
		sec := brief.Section{Layer: l.Path}
		for _, e := range l.Examples {
			p, err := render.RenderPath(e.Path, data)
			if err != nil {
				return brief.Brief{}, fmt.Errorf("layer %s: example %s: %w", l.Path, e.Path, err)
			}
			sec.Examples = append(sec.Examples, catalog.Example{Path: p, Note: e.Note})
		}
		b.Sections = append(b.Sections, sec)
	}
	return b, nil
}

func (s *Scaffolder) Add(ctx context.Context, dir, layer string, answers map[string]string) (AnswersFile, error) {
	prior, err := ReadAnswersFile(dir)
	if err != nil {
		return AnswersFile{}, err
	}
	resolved, err := s.Catalog.Resolve([]string{layer})
	if err != nil {
		return AnswersFile{}, fmt.Errorf("resolve layers: %w", err)
	}
	var fresh []catalog.Layer
	names := slices.Clone(prior.Layers)
	for _, l := range resolved {
		if !slices.Contains(prior.Layers, l.Path) {
			fresh = append(fresh, l)
			names = append(names, l.Path)
		}
	}
	if len(fresh) == 0 {
		return prior, nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return AnswersFile{}, fmt.Errorf("resolve %s: %w", dir, err)
	}
	name := filepath.Base(abs)
	af, err := s.apply(ctx, dir, name, fresh, names, prior, answers)
	if err != nil {
		return AnswersFile{}, err
	}
	freshNames := make([]string, len(fresh))
	for i, l := range fresh {
		freshNames[i] = l.Path
	}
	b, err := buildBrief(name, fresh, freshNames, af)
	if err != nil {
		return AnswersFile{}, err
	}
	if len(b.Sections) == 0 {
		return af, nil
	}
	if err := brief.Write(dir, b); err != nil {
		return AnswersFile{}, fmt.Errorf("write brief: %w", err)
	}
	return af, nil
}

func ReadAnswersFile(dir string) (AnswersFile, error) {
	data, err := os.ReadFile(filepath.Join(dir, AnswersFileName))
	if errors.Is(err, os.ErrNotExist) {
		return AnswersFile{}, fmt.Errorf("%w: %s", ErrNotScaffolded, dir)
	}
	if err != nil {
		return AnswersFile{}, fmt.Errorf("read %s: %w", AnswersFileName, err)
	}
	var af AnswersFile
	if err := yaml.Unmarshal(data, &af); err != nil {
		return AnswersFile{}, fmt.Errorf("decode %s: %w", AnswersFileName, err)
	}
	return af, nil
}

func (s *Scaffolder) apply(ctx context.Context, dir, name string, layers []catalog.Layer, names []string, prior AnswersFile, set map[string]string) (AnswersFile, error) {
	answers, err := s.answer(ctx, layers, name, prior.About, set, prior.Answers, names)
	if err != nil {
		return AnswersFile{}, err
	}

	data := render.Data{Name: name, About: prior.About, Answers: answers, Layers: names}
	writes, err := render.Plan(os.DirFS(dir), layers, data)
	if err != nil {
		return AnswersFile{}, fmt.Errorf("plan files: %w", err)
	}
	if err := os.MkdirAll(dir, modeDir); err != nil {
		return AnswersFile{}, fmt.Errorf("create target: %w", err)
	}
	if err := render.Apply(dir, writes); err != nil {
		return AnswersFile{}, err
	}

	skills := slices.DeleteFunc(dedupSkills(layers), func(sk string) bool {
		return slices.Contains(prior.Skills, sk)
	})
	if len(skills) > 0 {
		argv := []string{"npx", "skills", "add", LibrarySource, "-y", "-a", "claude-code"}
		for _, sk := range skills {
			argv = append(argv, "--skill", sk)
		}
		if err := s.Runner.Run(ctx, dir, argv...); err != nil {
			return AnswersFile{}, fmt.Errorf("install skills: %w", err)
		}
	}
	for _, l := range layers {
		for _, post := range l.Post {
			argv := strings.Fields(post)
			if len(argv) == 0 {
				continue
			}
			if err := s.Runner.Run(ctx, dir, argv...); err != nil {
				return AnswersFile{}, fmt.Errorf("layer %s: run %q: %w", l.Path, post, err)
			}
		}
	}

	allSkills := slices.Clone(prior.Skills)
	for _, sk := range skills {
		if !slices.Contains(allSkills, sk) {
			allSkills = append(allSkills, sk)
		}
	}
	af := AnswersFile{Catalog: s.Catalog.Ref, About: prior.About, Layers: names, Answers: answers, Skills: allSkills}
	out, err := yaml.Marshal(af)
	if err != nil {
		return AnswersFile{}, fmt.Errorf("encode %s: %w", AnswersFileName, err)
	}
	if err := os.WriteFile(filepath.Join(dir, AnswersFileName), out, modeAnswer); err != nil {
		return AnswersFile{}, fmt.Errorf("write %s: %w", AnswersFileName, err)
	}
	return af, nil
}

func ensureEmpty(dir string) error {
	entries, err := os.ReadDir(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case errors.Is(err, syscall.ENOTDIR):
		return fmt.Errorf("target %s is not a directory", dir)
	case err != nil:
		return fmt.Errorf("read target: %w", err)
	case len(entries) > 0:
		return fmt.Errorf("%w: %s", ErrTargetNotEmpty, dir)
	}
	return nil
}

func dedupSkills(layers []catalog.Layer) []string {
	var out []string
	for _, l := range layers {
		for _, s := range l.Skills {
			if !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}

func (s *Scaffolder) answer(ctx context.Context, layers []catalog.Layer, name, about string, set map[string]string, prior map[string]any, names []string) (map[string]any, error) {
	answers := maps.Clone(prior)
	if answers == nil {
		answers = map[string]any{}
	}
	for _, k := range slices.Sorted(maps.Keys(set)) {
		if _, done := prior[k]; done {
			return nil, fmt.Errorf("answer %q is already recorded in %s", k, AnswersFileName)
		}
	}
	known := map[string]bool{}
	given := maps.Clone(set)
	if given == nil {
		given = map[string]string{}
	}
	for _, l := range layers {
		if s.Asker != nil {
			asked, err := s.askLayer(ctx, l, given, render.Data{Name: name, About: about, Answers: answers, Layers: names})
			if err != nil {
				return nil, err
			}
			maps.Copy(given, asked)
		}
		for _, q := range l.Questions {
			known[q.Name] = true
			if _, done := answers[q.Name]; done {
				continue
			}
			raw, ok := given[q.Name]
			if !ok {
				if q.Default == "" {
					return nil, MissingAnswerError{Layer: l.Path, Question: q.Name}
				}
				var err error
				raw, err = renderDefault(q, render.Data{Name: name, About: about, Answers: answers, Layers: names})
				if err != nil {
					return nil, fmt.Errorf("layer %s: %w", l.Path, err)
				}
			}
			v, err := parseAnswer(q, raw)
			if err != nil {
				return nil, fmt.Errorf("layer %s: %w", l.Path, err)
			}
			answers[q.Name] = v
		}
	}
	for _, k := range slices.Sorted(maps.Keys(set)) {
		if !known[k] {
			return nil, fmt.Errorf("unknown answer %q: no selected layer asks it", k)
		}
	}
	return answers, nil
}

func (s *Scaffolder) askLayer(ctx context.Context, l catalog.Layer, given map[string]string, data render.Data) (map[string]string, error) {
	var qs []catalog.Question
	for _, q := range l.Questions {
		if _, done := given[q.Name]; done {
			continue
		}
		if _, done := data.Answers[q.Name]; done {
			continue
		}
		if q.Default != "" {
			def, err := renderDefault(q, data)
			if err != nil {
				def = ""
			}
			q.Default = def
		}
		qs = append(qs, q)
	}
	if len(qs) == 0 {
		return nil, nil
	}
	asked, err := s.Asker.Ask(ctx, l.Path, qs)
	if err != nil {
		return nil, fmt.Errorf("layer %s: ask questions: %w", l.Path, err)
	}
	out := map[string]string{}
	for _, q := range qs {
		if v := asked[q.Name]; v != "" {
			out[q.Name] = v
		}
	}
	return out, nil
}

func renderDefault(q catalog.Question, data render.Data) (string, error) {
	t, err := template.New(q.Name).Delims(leftDelim, rightDelim).Option("missingkey=error").Parse(q.Default)
	if err != nil {
		return "", fmt.Errorf("question %q: parse default: %w", q.Name, err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("question %q: render default: %w", q.Name, err)
	}
	return buf.String(), nil
}

func parseAnswer(q catalog.Question, raw string) (any, error) {
	switch q.Kind {
	case catalog.KindBool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return nil, fmt.Errorf("question %q: %q is not a bool", q.Name, raw)
		}
		return b, nil
	case catalog.KindChoice:
		if !slices.Contains(q.Choices, raw) {
			return nil, fmt.Errorf("question %q: %q is not one of %s", q.Name, raw, strings.Join(q.Choices, ", "))
		}
		return raw, nil
	default:
		return raw, nil
	}
}
