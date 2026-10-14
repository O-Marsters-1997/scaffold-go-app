package render_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/render"
)

func layer(name string, files fstest.MapFS) catalog.Layer {
	return catalog.Layer{Path: name, Files: files}
}

func file(content string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(content)} }

var data = render.Data{
	Name:    "demo",
	Answers: map[string]any{"db": "postgres", "empty": "", "up": "../.."},
	Layers:  []string{"base", "go"},
}

func TestPlan(t *testing.T) {
	tests := []struct {
		name   string
		target fs.FS
		layers []catalog.Layer
		want   []render.Write
	}{
		{
			name:   "plain file is copied verbatim",
			target: fstest.MapFS{},
			layers: []catalog.Layer{layer("base", fstest.MapFS{"README.md": file("hi [[ .Name ]]")})},
			want:   []render.Write{{Path: "README.md", Op: render.OpCreate, Layer: "base", Mode: 0o644, Content: []byte("hi [[ .Name ]]")}},
		},
		{
			name:   "tmpl renders and drops the suffix",
			target: fstest.MapFS{},
			layers: []catalog.Layer{layer("base", fstest.MapFS{"go.mod.tmpl": file("module [[ .Name ]]\ndb [[ .Answers.db ]]")})},
			want:   []render.Write{{Path: "go.mod", Op: render.OpCreate, Layer: "base", Mode: 0o644, Content: []byte("module demo\ndb postgres")}},
		},
		{
			name:   "go template braces pass through",
			target: fstest.MapFS{},
			layers: []catalog.Layer{layer("base", fstest.MapFS{"ci.yml.tmpl": file("run: ${{ matrix.os }} [[ .Name ]]")})},
			want:   []render.Write{{Path: "ci.yml", Op: render.OpCreate, Layer: "base", Mode: 0o644, Content: []byte("run: ${{ matrix.os }} demo")}},
		},
		{
			name:   "append is an append op",
			target: fstest.MapFS{},
			layers: []catalog.Layer{layer("go", fstest.MapFS{"AGENTS.md.append": file("go notes [[ .Name ]]")})},
			want:   []render.Write{{Path: "AGENTS.md", Op: render.OpAppend, Layer: "go", Mode: 0o644, Content: []byte("go notes [[ .Name ]]")}},
		},
		{
			name:   "append.tmpl renders then appends",
			target: fstest.MapFS{},
			layers: []catalog.Layer{layer("go", fstest.MapFS{"AGENTS.md.append.tmpl": file("go notes [[ .Name ]]")})},
			want:   []render.Write{{Path: "AGENTS.md", Op: render.OpAppend, Layer: "go", Mode: 0o644, Content: []byte("go notes demo")}},
		},
		{
			name:   "append onto an existing target file is allowed",
			target: fstest.MapFS{"AGENTS.md": file("old")},
			layers: []catalog.Layer{layer("go", fstest.MapFS{"AGENTS.md.append": file("new")})},
			want:   []render.Write{{Path: "AGENTS.md", Op: render.OpAppend, Layer: "go", Mode: 0o644, Content: []byte("new")}},
		},
		{
			name:   "paths render",
			target: fstest.MapFS{},
			layers: []catalog.Layer{layer("base", fstest.MapFS{"cmd/[[ .Name ]]/main.go": file("package main")})},
			want:   []render.Write{{Path: "cmd/demo/main.go", Op: render.OpCreate, Layer: "base", Mode: 0o644, Content: []byte("package main")}},
		},
		{
			name:   "shebang gets exec mode",
			target: fstest.MapFS{},
			layers: []catalog.Layer{layer("base", fstest.MapFS{"scripts/run.sh": file("#!/bin/sh\necho hi")})},
			want:   []render.Write{{Path: "scripts/run.sh", Op: render.OpCreate, Layer: "base", Mode: 0o755, Content: []byte("#!/bin/sh\necho hi")}},
		},
		{
			name:   "layer without a files directory plans nothing",
			target: fstest.MapFS{},
			layers: []catalog.Layer{{Path: "empty", Files: os.DirFS(filepath.Join(t.TempDir(), "missing"))}},
			want:   nil,
		},
		{
			name:   "layers plan in order, append after create",
			target: fstest.MapFS{},
			layers: []catalog.Layer{
				layer("base", fstest.MapFS{"AGENTS.md": file("base")}),
				layer("go", fstest.MapFS{"AGENTS.md.append": file("go")}),
			},
			want: []render.Write{
				{Path: "AGENTS.md", Op: render.OpCreate, Layer: "base", Mode: 0o644, Content: []byte("base")},
				{Path: "AGENTS.md", Op: render.OpAppend, Layer: "go", Mode: 0o644, Content: []byte("go")},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := render.Plan(tt.target, tt.layers, data)
			if err != nil {
				t.Fatalf("Plan() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Plan() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPlanConflict(t *testing.T) {
	tests := []struct {
		name   string
		target fs.FS
		layers []catalog.Layer
		want   render.ConflictError
	}{
		{
			name:   "existing file on disk",
			target: fstest.MapFS{"README.md": file("x")},
			layers: []catalog.Layer{layer("base", fstest.MapFS{"README.md": file("y")})},
			want:   render.ConflictError{Path: "README.md", Layer: "base"},
		},
		{
			name:   "existing file on disk via tmpl",
			target: fstest.MapFS{"go.mod": file("x")},
			layers: []catalog.Layer{layer("base", fstest.MapFS{"go.mod.tmpl": file("y")})},
			want:   render.ConflictError{Path: "go.mod", Layer: "base"},
		},
		{
			name:   "two layers write the same file",
			target: fstest.MapFS{},
			layers: []catalog.Layer{
				layer("base", fstest.MapFS{"justfile": file("a")}),
				layer("go", fstest.MapFS{"justfile": file("b")}),
			},
			want: render.ConflictError{Path: "justfile", Layer: "go", Owner: "base"},
		},
		{
			name:   "create after an earlier layer appends",
			target: fstest.MapFS{},
			layers: []catalog.Layer{
				layer("base", fstest.MapFS{"AGENTS.md.append": file("a")}),
				layer("go", fstest.MapFS{"AGENTS.md": file("b")}),
			},
			want: render.ConflictError{Path: "AGENTS.md", Layer: "go", Owner: "base"},
		},
		{
			name:   "rendered paths collide across layers",
			target: fstest.MapFS{},
			layers: []catalog.Layer{
				layer("base", fstest.MapFS{"demo.txt": file("a")}),
				layer("go", fstest.MapFS{"[[ .Name ]].txt.tmpl": file("b")}),
			},
			want: render.ConflictError{Path: "demo.txt", Layer: "go", Owner: "base"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := render.Plan(tt.target, tt.layers, data)
			var got render.ConflictError
			if !errors.As(err, &got) {
				t.Fatalf("Plan() error = %v, want ConflictError", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ConflictError mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPlanTemplateError(t *testing.T) {
	tests := []struct {
		name  string
		files fstest.MapFS
	}{
		{"bad content syntax", fstest.MapFS{"a.tmpl": file("[[ .Name")}},
		{"missing key", fstest.MapFS{"a.tmpl": file("[[ .Answers.nope ]]")}},
		{"path escapes target", fstest.MapFS{"[[ .Answers.up ]]/x.append": file("x")}},
		{"path renders empty", fstest.MapFS{"[[ .Answers.empty ]].append": file("x")}},
		{"bad path template", fstest.MapFS{"[[ .Nope ]]/a": file("x")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := render.Plan(fstest.MapFS{}, []catalog.Layer{layer("base", tt.files)}, data); err == nil {
				t.Error("Plan() error = nil, want error")
			}
		})
	}
}

func TestPlanDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	layers := []catalog.Layer{layer("base", fstest.MapFS{"a/b.txt": file("x")})}
	if _, err := render.Plan(os.DirFS(dir), layers, data); err != nil {
		t.Fatalf("Plan() error = %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("target has %d entries after Plan, want 0", len(entries))
	}
}

func TestApply(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("existing\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	writes := []render.Write{
		{Path: "deep/nested/file.txt", Op: render.OpCreate, Mode: 0o644, Content: []byte("hello")},
		{Path: "scripts/run.sh", Op: render.OpCreate, Mode: 0o755, Content: []byte("#!/bin/sh\n")},
		{Path: "NOTES.md", Op: render.OpAppend, Mode: 0o644, Content: []byte("one\n")},
		{Path: "NOTES.md", Op: render.OpAppend, Mode: 0o644, Content: []byte("two\n")},
		{Path: "AGENTS.md", Op: render.OpAppend, Mode: 0o644, Content: []byte("added\n")},
	}
	if err := render.Apply(dir, writes); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}

	wantContent := map[string]string{
		"deep/nested/file.txt": "hello",
		"scripts/run.sh":       "#!/bin/sh\n",
		"NOTES.md":             "one\ntwo\n",
		"AGENTS.md":            "existing\nadded\n",
	}
	for p, want := range wantContent {
		got, err := os.ReadFile(filepath.Join(dir, p))
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(want, string(got)); diff != "" {
			t.Errorf("%s mismatch (-want +got):\n%s", p, diff)
		}
	}

	wantMode := map[string]fs.FileMode{
		"scripts/run.sh": 0o755,
		"NOTES.md":       0o644,
		"AGENTS.md":      0o600,
	}
	for p, want := range wantMode {
		info, err := os.Stat(filepath.Join(dir, p))
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s mode = %o, want %o", p, got, want)
		}
	}
}

func TestApplyRefusesExistingCreate(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := render.Apply(dir, []render.Write{{Path: "a.txt", Op: render.OpCreate, Mode: 0o644, Content: []byte("clobber")}})
	if !errors.Is(err, fs.ErrExist) {
		t.Errorf("Apply() error = %v, want fs.ErrExist", err)
	}
}

func TestRenderPath(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"plain", "internal/a.go", "internal/a.go", false},
		{"templated", "cmd/[[ .Name ]]/main.go", "cmd/demo/main.go", false},
		{"answer", "[[ .Answers.db ]]/x", "postgres/x", false},
		{"escapes", "[[ .Answers.up ]]/x", "", true},
		{"missing key", "[[ .Answers.nope ]]/x", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := render.RenderPath(tt.in, data)
			if (err != nil) != tt.wantErr {
				t.Fatalf("RenderPath() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("RenderPath() = %q, want %q", got, tt.want)
			}
		})
	}
}
