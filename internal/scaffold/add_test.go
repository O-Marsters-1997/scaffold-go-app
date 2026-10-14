package scaffold_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/render"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/scaffold"
)

var addCatalog = fstest.MapFS{
	"layers/base/layer.yaml": file(`
skills: [tdd]
questions:
  - {name: owner, kind: string, default: "[[ .Name ]]-team"}
`),
	"layers/base/files/README.md.tmpl": file("# [[ .Name ]] by [[ .Answers.owner ]]"),
	"layers/infra/postgres/layer.yaml": file(`
requires: [base]
skills: [tdd, postgres-best-practices]
post: [make db]
questions:
  - {name: dbname, kind: string}
`),
	"layers/infra/postgres/files/db.sql.tmpl":     file("-- [[ .Answers.dbname ]] for [[ .Answers.owner ]]"),
	"layers/infra/postgres/files/Justfile.append": file("db:\n"),
}

func scaffoldBase(t *testing.T) (string, scaffold.Scaffolder) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "demo")
	s := scaffold.Scaffolder{Catalog: newCatalog(t, addCatalog), Runner: &fakeRunner{}}
	if _, err := s.New(context.Background(), scaffold.Request{Dir: dir, Name: "demo", About: "Sync Strava", Layers: []string{"base"}, Answers: map[string]string{"owner": "me"}}); err != nil {
		t.Fatalf("New: %v", err)
	}
	return dir, s
}

func TestAdd(t *testing.T) {
	dir, s := scaffoldBase(t)
	r := &fakeRunner{}
	s.Runner = r

	got, err := s.Add(context.Background(), dir, "infra/postgres", map[string]string{"dbname": "app"})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}

	want := scaffold.AnswersFile{
		Catalog: "abc123",
		About:   "Sync Strava",
		Layers:  []string{"base", "infra/postgres"},
		Answers: map[string]any{"owner": "me", "dbname": "app"},
		Skills:  []string{"tdd", "postgres-best-practices"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Add answers (-want +got):\n%s", diff)
	}
	onDisk, err := scaffold.ReadAnswersFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, onDisk); diff != "" {
		t.Errorf("%s (-want +got):\n%s", scaffold.AnswersFileName, diff)
	}

	wantArgv := [][]string{
		{"npx", "skills", "add", scaffold.LibrarySource, "-y", "-a", "claude-code", "--skill", "postgres-best-practices"},
		{"make", "db"},
	}
	if diff := cmp.Diff(wantArgv, r.argvs()); diff != "" {
		t.Errorf("runner argv (-want +got):\n%s", diff)
	}
	sql, err := os.ReadFile(filepath.Join(dir, "db.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if string(sql) != "-- app for me" {
		t.Errorf("db.sql = %q", sql)
	}
}

func TestAddAlreadyApplied(t *testing.T) {
	dir, s := scaffoldBase(t)
	r := &fakeRunner{}
	s.Runner = r

	got, err := s.Add(context.Background(), dir, "base", nil)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if diff := cmp.Diff([]string{"base"}, got.Layers); diff != "" {
		t.Errorf("layers (-want +got):\n%s", diff)
	}
	if len(r.calls) != 0 {
		t.Errorf("runner called: %v", r.calls)
	}
}

func TestAddErrors(t *testing.T) {
	t.Run("not scaffolded", func(t *testing.T) {
		s := scaffold.Scaffolder{Catalog: newCatalog(t, addCatalog), Runner: &fakeRunner{}}
		_, err := s.Add(context.Background(), t.TempDir(), "infra/postgres", nil)
		if !errors.Is(err, scaffold.ErrNotScaffolded) {
			t.Errorf("Add error = %v, want ErrNotScaffolded", err)
		}
	})

	t.Run("conflict writes nothing", func(t *testing.T) {
		dir, s := scaffoldBase(t)
		r := &fakeRunner{}
		s.Runner = r
		if err := os.WriteFile(filepath.Join(dir, "db.sql"), []byte("mine"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := s.Add(context.Background(), dir, "infra/postgres", map[string]string{"dbname": "app"})
		var conflict render.ConflictError
		if !errors.As(err, &conflict) || conflict.Path != "db.sql" {
			t.Fatalf("Add error = %v, want ConflictError for db.sql", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "Justfile")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Justfile written: %v", err)
		}
		if len(r.calls) != 0 {
			t.Errorf("runner called: %v", r.calls)
		}
		af, err := scaffold.ReadAnswersFile(dir)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff([]string{"base"}, af.Layers); diff != "" {
			t.Errorf("layers (-want +got):\n%s", diff)
		}
	})

	t.Run("rejects overriding a recorded answer", func(t *testing.T) {
		dir, s := scaffoldBase(t)
		_, err := s.Add(context.Background(), dir, "infra/postgres", map[string]string{"dbname": "app", "owner": "you"})
		if err == nil {
			t.Fatal("Add succeeded, want error for recorded answer owner")
		}
	})

	t.Run("missing answer", func(t *testing.T) {
		dir, s := scaffoldBase(t)
		_, err := s.Add(context.Background(), dir, "infra/postgres", nil)
		var missing scaffold.MissingAnswerError
		if !errors.As(err, &missing) {
			t.Errorf("Add error = %v, want MissingAnswerError", err)
		}
	})
}
