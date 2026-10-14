package brief_test

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/brief"
	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
)

var update = flag.Bool("update", false, "rewrite golden files")

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), got); diff != "" {
		t.Errorf("%s (-want +got):\n%s", name, diff)
	}
}

func cliBrief() brief.Brief {
	return brief.Brief{
		About:  "A tool that greets people",
		Layers: []string{"base", "go/cli"},
		Sections: []brief.Section{{
			Layer: "go/cli",
			Examples: []catalog.Example{
				{Path: "internal/commands/commands.go", Note: "hello command; keep the command registration pattern"},
				{Path: "e2e/tests/hello.txtar", Note: "e2e for the hello command"},
			},
		}},
	}
}

func TestWriteCreatesBrief(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("# Agents\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := brief.Write(dir, cliBrief()); err != nil {
		t.Fatal(err)
	}
	golden(t, "create_brief.golden", read(t, dir, brief.FileName))
	golden(t, "create_agents.golden", read(t, dir, "AGENTS.md"))
}

func TestWriteEmptyAbout(t *testing.T) {
	dir := t.TempDir()
	b := cliBrief()
	b.About = ""
	if err := brief.Write(dir, b); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, brief.FileName)
	if !strings.Contains(got, "See the Purpose section in CONTEXT.md.") {
		t.Errorf("BRIEF.md lacks CONTEXT.md wording:\n%s", got)
	}
	if got, want := read(t, dir, "AGENTS.md"), brief.PointerLine+"\n"; got != want {
		t.Errorf("AGENTS.md = %q, want %q", got, want)
	}
}

func TestWriteAppendsSections(t *testing.T) {
	dir := t.TempDir()
	if err := brief.Write(dir, cliBrief()); err != nil {
		t.Fatal(err)
	}
	more := brief.Brief{
		About:  "ignored on append",
		Layers: []string{"web/spa"},
		Sections: []brief.Section{{
			Layer:    "web/spa",
			Examples: []catalog.Example{{Path: "web/src/App.tsx", Note: "sample page"}},
		}},
	}
	if err := brief.Write(dir, more); err != nil {
		t.Fatal(err)
	}
	if err := brief.Write(dir, brief.Brief{}); err != nil {
		t.Fatal(err)
	}
	golden(t, "append_brief.golden", read(t, dir, brief.FileName))
	if got := strings.Count(read(t, dir, "AGENTS.md"), brief.PointerLine); got != 1 {
		t.Errorf("pointer line count = %d, want 1", got)
	}
}
