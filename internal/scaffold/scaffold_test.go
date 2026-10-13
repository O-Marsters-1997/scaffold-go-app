package scaffold_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
	"gopkg.in/yaml.v3"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/render"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/scaffold"
)

type call struct {
	Dir  string
	Argv []string
}

type fakeRunner struct {
	calls []call
	err   error
}

func (f *fakeRunner) Run(_ context.Context, dir string, argv ...string) error {
	f.calls = append(f.calls, call{Dir: dir, Argv: argv})
	return f.err
}

func (f *fakeRunner) argvs() [][]string {
	var out [][]string
	for _, c := range f.calls {
		out = append(out, c.Argv)
	}
	return out
}

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func newCatalog(t *testing.T, files fstest.MapFS) *catalog.Catalog {
	t.Helper()
	c, err := catalog.Load(files, "abc123")
	if err != nil {
		t.Fatalf("catalog.Load: %v", err)
	}
	return c
}

var baseCatalog = fstest.MapFS{
	"layers/base/layer.yaml": file(`
skills: [tdd, commit]
post: [git init]
questions:
  - {name: owner, kind: string, default: "[[ .Name ]]-team"}
`),
	"layers/base/files/README.md.tmpl": file("# [[ .Name ]] by [[ .Answers.owner ]]"),
	"layers/go/layer.yaml": file(`
requires: [base]
skills: [commit, go-idiomatic]
post: [go mod tidy]
questions:
  - {name: cgo, kind: bool, default: "false"}
  - {name: db, kind: choice, choices: [postgres, sqlite], default: sqlite}
`),
	"layers/go/files/main.go": file("package main"),
}

func TestNew(t *testing.T) {
	c := newCatalog(t, baseCatalog)
	dir := filepath.Join(t.TempDir(), "demo")
	r := &fakeRunner{}
	s := scaffold.Scaffolder{Catalog: c, Runner: r}

	got, err := s.New(context.Background(), scaffold.Request{
		Dir:     dir,
		Name:    "demo",
		Layers:  []string{"go"},
		Answers: map[string]string{"cgo": "true"},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	want := scaffold.AnswersFile{
		Catalog: "abc123",
		Layers:  []string{"base", "go"},
		Answers: map[string]any{"owner": "demo-team", "cgo": true, "db": "sqlite"},
		Skills:  []string{"tdd", "commit", "go-idiomatic"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("New answers (-want +got):\n%s", diff)
	}

	wantArgv := [][]string{
		{"npx", "skills", "add", scaffold.LibrarySource, "-y", "--skill", "tdd", "--skill", "commit", "--skill", "go-idiomatic"},
		{"git", "init"},
		{"go", "mod", "tidy"},
	}
	if diff := cmp.Diff(wantArgv, r.argvs()); diff != "" {
		t.Errorf("runner argv (-want +got):\n%s", diff)
	}
	for _, c := range r.calls {
		if c.Dir != dir {
			t.Errorf("runner dir = %q, want %q", c.Dir, dir)
		}
	}

	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(readme) != "# demo by demo-team" {
		t.Errorf("README.md = %q", readme)
	}

	raw, err := os.ReadFile(filepath.Join(dir, scaffold.AnswersFileName))
	if err != nil {
		t.Fatal(err)
	}
	var onDisk scaffold.AnswersFile
	if err := yaml.Unmarshal(raw, &onDisk); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, onDisk); diff != "" {
		t.Errorf("%s (-want +got):\n%s", scaffold.AnswersFileName, diff)
	}
}

func TestNewSkipsSkillsInstallWhenNoSkills(t *testing.T) {
	c := newCatalog(t, fstest.MapFS{
		"layers/base/layer.yaml":      file("post: [git init]"),
		"layers/base/files/README.md": file("hi"),
	})
	r := &fakeRunner{}
	s := scaffold.Scaffolder{Catalog: c, Runner: r}

	if _, err := s.New(context.Background(), scaffold.Request{Dir: filepath.Join(t.TempDir(), "x"), Name: "x", Layers: []string{"base"}}); err != nil {
		t.Fatalf("New: %v", err)
	}
	if diff := cmp.Diff([][]string{{"git", "init"}}, r.argvs()); diff != "" {
		t.Errorf("runner argv (-want +got):\n%s", diff)
	}
}

func TestNewErrors(t *testing.T) {
	t.Run("non-empty target", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "keep"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		s := scaffold.Scaffolder{Catalog: newCatalog(t, baseCatalog), Runner: &fakeRunner{}}
		_, err := s.New(context.Background(), scaffold.Request{Dir: dir, Name: "demo", Layers: []string{"base"}})
		if !errors.Is(err, scaffold.ErrTargetNotEmpty) {
			t.Errorf("New error = %v, want ErrTargetNotEmpty", err)
		}
	})

	t.Run("missing answer", func(t *testing.T) {
		c := newCatalog(t, fstest.MapFS{
			"layers/base/layer.yaml":      file("questions:\n  - {name: bin, kind: string}"),
			"layers/base/files/README.md": file("hi"),
		})
		dir := filepath.Join(t.TempDir(), "x")
		r := &fakeRunner{}
		s := scaffold.Scaffolder{Catalog: c, Runner: r}
		_, err := s.New(context.Background(), scaffold.Request{Dir: dir, Name: "x", Layers: []string{"base"}})
		var missing scaffold.MissingAnswerError
		if !errors.As(err, &missing) {
			t.Fatalf("New error = %v, want MissingAnswerError", err)
		}
		if want := (scaffold.MissingAnswerError{Layer: "base", Question: "bin"}); missing != want {
			t.Errorf("MissingAnswerError = %+v, want %+v", missing, want)
		}
		if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("target was created: %v", err)
		}
		if len(r.calls) != 0 {
			t.Errorf("runner called: %v", r.calls)
		}
	})

	t.Run("conflict leaves target untouched", func(t *testing.T) {
		c := newCatalog(t, fstest.MapFS{
			"layers/base/layer.yaml":      file("skills: [tdd]"),
			"layers/base/files/Justfile":  file("a"),
			"layers/go/layer.yaml":        file("requires: [base]"),
			"layers/go/files/Justfile":    file("b"),
			"layers/go/files/other.txt":   file("c"),
			"layers/base/files/other.txt": file("d"),
		})
		dir := filepath.Join(t.TempDir(), "x")
		r := &fakeRunner{}
		s := scaffold.Scaffolder{Catalog: c, Runner: r}
		_, err := s.New(context.Background(), scaffold.Request{Dir: dir, Name: "x", Layers: []string{"go"}})
		var conflict render.ConflictError
		if !errors.As(err, &conflict) {
			t.Fatalf("New error = %v, want ConflictError", err)
		}
		if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("target was created: %v", err)
		}
		if len(r.calls) != 0 {
			t.Errorf("runner called: %v", r.calls)
		}
	})

	t.Run("runner failure", func(t *testing.T) {
		boom := errors.New("boom")
		s := scaffold.Scaffolder{Catalog: newCatalog(t, baseCatalog), Runner: &fakeRunner{err: boom}}
		_, err := s.New(context.Background(), scaffold.Request{Dir: filepath.Join(t.TempDir(), "x"), Name: "x", Layers: []string{"base"}})
		if !errors.Is(err, boom) {
			t.Errorf("New error = %v, want boom", err)
		}
	})
}

func TestNewRejectsBadAnswers(t *testing.T) {
	tests := []struct {
		name    string
		answers map[string]string
		want    string
	}{
		{"bool not parseable", map[string]string{"cgo": "maybe"}, "not a bool"},
		{"choice outside choices", map[string]string{"db": "mysql"}, "not one of postgres, sqlite"},
		{"unknown key", map[string]string{"nope": "1"}, "unknown answer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := scaffold.Scaffolder{Catalog: newCatalog(t, baseCatalog), Runner: &fakeRunner{}}
			dir := filepath.Join(t.TempDir(), "x")
			_, err := s.New(context.Background(), scaffold.Request{Dir: dir, Name: "x", Layers: []string{"go"}, Answers: tt.answers})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("New error = %v, want containing %q", err, tt.want)
			}
			if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("target was created: %v", err)
			}
		})
	}
}
