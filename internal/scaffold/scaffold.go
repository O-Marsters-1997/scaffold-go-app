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

func (e MissingAnswerError) Error() string {
	return fmt.Sprintf("layer %s: question %q has no answer and no default; pass --set %s=VALUE", e.Layer, e.Question, e.Question)
}

var ErrTargetNotEmpty = errors.New("target directory is not empty")

func (s *Scaffolder) New(ctx context.Context, req Request) (AnswersFile, error) {
	if err := ensureEmpty(req.Dir); err != nil {
		return AnswersFile{}, err
	}
	layers, err := s.Catalog.Resolve(req.Layers)
	if err != nil {
		return AnswersFile{}, fmt.Errorf("resolve layers: %w", err)
	}
	names := make([]string, len(layers))
	for i, l := range layers {
		names[i] = l.Path
	}

	answers, err := answer(layers, req, names)
	if err != nil {
		return AnswersFile{}, err
	}

	data := render.Data{Name: req.Name, Answers: answers, Layers: names}
	writes, err := render.Plan(os.DirFS(req.Dir), layers, data)
	if err != nil {
		return AnswersFile{}, fmt.Errorf("plan files: %w", err)
	}
	if err := os.MkdirAll(req.Dir, modeDir); err != nil {
		return AnswersFile{}, fmt.Errorf("create target: %w", err)
	}
	if err := render.Apply(req.Dir, writes); err != nil {
		return AnswersFile{}, err
	}

	skills := dedupSkills(layers)
	if len(skills) > 0 {
		argv := []string{"npx", "skills", "add", LibrarySource, "-y"}
		for _, name := range skills {
			argv = append(argv, "--skill", name)
		}
		if err := s.Runner.Run(ctx, req.Dir, argv...); err != nil {
			return AnswersFile{}, fmt.Errorf("install skills: %w", err)
		}
	}
	for _, l := range layers {
		for _, post := range l.Post {
			argv := strings.Fields(post)
			if len(argv) == 0 {
				continue
			}
			if err := s.Runner.Run(ctx, req.Dir, argv...); err != nil {
				return AnswersFile{}, fmt.Errorf("layer %s: run %q: %w", l.Path, post, err)
			}
		}
	}

	af := AnswersFile{Catalog: s.Catalog.Ref, Layers: names, Answers: answers, Skills: skills}
	out, err := yaml.Marshal(af)
	if err != nil {
		return AnswersFile{}, fmt.Errorf("encode %s: %w", AnswersFileName, err)
	}
	if err := os.WriteFile(filepath.Join(req.Dir, AnswersFileName), out, modeAnswer); err != nil {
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

func answer(layers []catalog.Layer, req Request, names []string) (map[string]any, error) {
	answers := map[string]any{}
	known := map[string]bool{}
	for _, l := range layers {
		for _, q := range l.Questions {
			known[q.Name] = true
			if _, done := answers[q.Name]; done {
				continue
			}
			raw, ok := req.Answers[q.Name]
			if !ok {
				if q.Default == "" {
					return nil, MissingAnswerError{Layer: l.Path, Question: q.Name}
				}
				var err error
				raw, err = renderDefault(q, render.Data{Name: req.Name, Answers: answers, Layers: names})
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
	for _, k := range slices.Sorted(maps.Keys(req.Answers)) {
		if !known[k] {
			return nil, fmt.Errorf("unknown answer %q: no selected layer asks it", k)
		}
	}
	return answers, nil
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
