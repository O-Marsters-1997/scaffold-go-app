package catalog_test

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
)

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func TestLoad(t *testing.T) {
	fsys := fstest.MapFS{
		"presets.yaml":                file("cli:\n  description: A CLI\n  layers: [base, go]\n"),
		"layers/base/layer.yaml":      file("post: [git init]\n"),
		"layers/base/files/README.md": file("hi"),
		"layers/go/layer.yaml": file(`requires: [base]
questions:
  - {name: module, prompt: Go module path, kind: string, default: "x/[[ .Name ]]"}
skills: [go-idiomatic]
post: [go mod tidy]
`),
		"layers/web/notes.txt":     file("namespace only"),
		"layers/web/ui/layer.yaml": file("requires: [base]\n"),
	}

	got, err := catalog.Load(fsys, "abc123")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := &catalog.Catalog{
		Ref: "abc123",
		Layers: map[string]catalog.Layer{
			"base":   {Path: "base", Post: []string{"git init"}},
			"web/ui": {Path: "web/ui", Requires: []string{"base"}},
			"go": {
				Path:     "go",
				Requires: []string{"base"},
				Questions: []catalog.Question{{
					Name: "module", Prompt: "Go module path",
					Kind: catalog.KindString, Default: "x/[[ .Name ]]",
				}},
				Skills: []string{"go-idiomatic"},
				Post:   []string{"go mod tidy"},
			},
		},
		Presets: map[string]catalog.Preset{
			"cli": {Name: "cli", Description: "A CLI", Layers: []string{"base", "go"}},
		},
	}
	if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(catalog.Layer{}, "Files")); diff != "" {
		t.Errorf("Load() mismatch (-want +got):\n%s", diff)
	}
}

func TestLoadLayerFiles(t *testing.T) {
	fsys := fstest.MapFS{
		"layers/base/layer.yaml":      file(""),
		"layers/base/files/README.md": file("hi"),
	}
	c, err := catalog.Load(fsys, "r")
	if err != nil {
		t.Fatal(err)
	}
	b, err := fs.ReadFile(c.Layers["base"].Files, "README.md")
	if err != nil || string(b) != "hi" {
		t.Errorf("Files README.md = %q, %v, want hi", b, err)
	}
}

func TestLoadFilesNamedNamespace(t *testing.T) {
	fsys := fstest.MapFS{
		"layers/files/x/layer.yaml":  file(""),
		"layers/go/layer.yaml":       file(""),
		"layers/go/files/layer.yaml": file("not a layer"),
	}
	c, err := catalog.Load(fsys, "r")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Layers["files/x"]; !ok {
		t.Errorf("Layers = %v, want files/x present", c.Layers)
	}
	if _, ok := c.Layers["go/files"]; ok {
		t.Errorf("Layers = %v, want go/files absent", c.Layers)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name string
		fsys fstest.MapFS
		want error
	}{
		{
			name: "preset names unknown layer",
			fsys: fstest.MapFS{
				"layers/base/layer.yaml": file(""),
				"presets.yaml":           file("cli:\n  layers: [nope]\n"),
			},
			want: catalog.ErrUnknownLayer,
		},
		{
			name: "layer requires unknown layer",
			fsys: fstest.MapFS{"layers/go/layer.yaml": file("requires: [base]\n")},
			want: catalog.ErrUnknownLayer,
		},
		{
			name: "requires cycle",
			fsys: fstest.MapFS{
				"layers/a/layer.yaml": file("requires: [b]\n"),
				"layers/b/layer.yaml": file("requires: [a]\n"),
			},
			want: catalog.ErrRequiresCycle,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := catalog.Load(tt.fsys, "r"); !errors.Is(err, tt.want) {
				t.Errorf("Load() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestLoadMalformed(t *testing.T) {
	tests := map[string]fstest.MapFS{
		"bad layer yaml":  {"layers/base/layer.yaml": file("requires: [")},
		"bad presets":     {"presets.yaml": file("cli: [")},
		"unknown field":   {"layers/base/layer.yaml": file("bogus: 1\n")},
		"bad kind":        {"layers/base/layer.yaml": file("questions:\n  - {name: a, prompt: p, kind: nope}\n")},
		"choice no items": {"layers/base/layer.yaml": file("questions:\n  - {name: a, prompt: p, kind: choice}\n")},
	}
	for name, fsys := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := catalog.Load(fsys, "r"); err == nil {
				t.Error("Load() error = nil, want error")
			}
		})
	}
}

func TestResolve(t *testing.T) {
	fsys := fstest.MapFS{
		"layers/base/layer.yaml":   file(""),
		"layers/go/layer.yaml":     file("requires: [base]\n"),
		"layers/go/cli/layer.yaml": file("requires: [go]\n"),
		"layers/db/layer.yaml":     file("requires: [base]\n"),
	}
	c, err := catalog.Load(fsys, "r")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{"single root", []string{"base"}, []string{"base"}},
		{"parents first", []string{"go/cli"}, []string{"base", "go", "go/cli"}},
		{"deduped", []string{"go/cli", "go", "base"}, []string{"base", "go", "go/cli"}},
		{"order of request kept", []string{"db", "go"}, []string{"base", "db", "go"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.Resolve(tt.input)
			if err != nil {
				t.Fatalf("Resolve(%v) error = %v", tt.input, err)
			}
			var paths []string
			for _, l := range got {
				paths = append(paths, l.Path)
			}
			if diff := cmp.Diff(tt.want, paths); diff != "" {
				t.Errorf("Resolve(%v) (-want +got):\n%s", tt.input, diff)
			}
		})
	}
}

func TestResolveErrors(t *testing.T) {
	tests := []struct {
		name  string
		fsys  fstest.MapFS
		input []string
		want  error
	}{
		{
			name:  "unknown requested",
			fsys:  fstest.MapFS{"layers/base/layer.yaml": file("")},
			input: []string{"nope"},
			want:  catalog.ErrUnknownLayer,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := catalog.Load(tt.fsys, "r")
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if _, err := c.Resolve(tt.input); !errors.Is(err, tt.want) {
				t.Errorf("Resolve(%v) error = %v, want %v", tt.input, err, tt.want)
			}
		})
	}
}

func TestResolveCycle(t *testing.T) {
	tests := map[string]map[string]catalog.Layer{
		"two layers": {
			"a": {Path: "a", Requires: []string{"b"}},
			"b": {Path: "b", Requires: []string{"a"}},
		},
		"self": {"a": {Path: "a", Requires: []string{"a"}}},
	}
	for name, layers := range tests {
		t.Run(name, func(t *testing.T) {
			c := &catalog.Catalog{Layers: layers}
			if _, err := c.Resolve([]string{"a"}); !errors.Is(err, catalog.ErrRequiresCycle) {
				t.Errorf("Resolve(a) error = %v, want %v", err, catalog.ErrRequiresCycle)
			}
		})
	}
}

func TestLoadExamples(t *testing.T) {
	fsys := fstest.MapFS{
		"layers/go/layer.yaml": file(`examples:
  - {path: "cmd/[[ .Answers.bin ]]/main.go", note: templated}
  - {path: a.txt, note: plain}
  - {path: b.md, note: appended}
  - {path: c.md, note: appended template}
`),
		"layers/go/files/cmd/[[ .Answers.bin ]]/main.go.tmpl": file("x"),
		"layers/go/files/a.txt":                               file("x"),
		"layers/go/files/b.md.append":                         file("x"),
		"layers/go/files/c.md.append.tmpl":                    file("x"),
	}
	c, err := catalog.Load(fsys, "r")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := []catalog.Example{
		{Path: "cmd/[[ .Answers.bin ]]/main.go", Note: "templated"},
		{Path: "a.txt", Note: "plain"},
		{Path: "b.md", Note: "appended"},
		{Path: "c.md", Note: "appended template"},
	}
	if diff := cmp.Diff(want, c.Layers["go"].Examples); diff != "" {
		t.Errorf("Examples mismatch (-want +got):\n%s", diff)
	}
}

func TestLoadUnknownExample(t *testing.T) {
	fsys := fstest.MapFS{
		"layers/go/layer.yaml": file("examples:\n  - {path: gone.go, note: n}\n"),
	}
	_, err := catalog.Load(fsys, "r")
	if !errors.Is(err, catalog.ErrUnknownExample) {
		t.Fatalf("Load() error = %v, want ErrUnknownExample", err)
	}
	for _, s := range []string{"go", "gone.go"} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("error %q does not name %q", err, s)
		}
	}
}
