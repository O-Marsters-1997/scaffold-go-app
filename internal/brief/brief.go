package brief

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
)

const (
	FileName    = "BRIEF.md"
	PointerLine = "> New project: read BRIEF.md first. Remove this line when you delete it."
)

const agentsFile = "AGENTS.md"

//go:embed brief.md.tmpl
var tmplSource string

var tmpl = template.Must(template.New("brief").Parse(tmplSource))

type Section struct {
	Layer    string
	Examples []catalog.Example
}

type Brief struct {
	About    string
	Layers   []string
	Sections []Section
}

// Write creates BRIEF.md in dir, or appends b.Sections to an existing one,
// then ensures AGENTS.md starts with PointerLine.
func Write(dir string, b Brief) error {
	if err := writeBrief(filepath.Join(dir, FileName), b); err != nil {
		return err
	}
	return writePointer(filepath.Join(dir, agentsFile))
}

func writeBrief(path string, b Brief) error {
	existing, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		b.About = strings.TrimSpace(b.About)
		return execAndWrite(path, "brief", b, nil)
	case err != nil:
		return fmt.Errorf("read brief: %w", err)
	}
	if !bytes.HasSuffix(existing, []byte("\n")) {
		existing = append(existing, '\n')
	}
	return execAndWrite(path, "sections", b.Sections, existing)
}

func execAndWrite(path, name string, data any, prefix []byte) error {
	buf := bytes.NewBuffer(append([]byte(nil), prefix...))
	if err := tmpl.ExecuteTemplate(buf, name, data); err != nil {
		return fmt.Errorf("render brief: %w", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write brief: %w", err)
	}
	return nil
}

func writePointer(path string) error {
	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read agents file: %w", err)
	}
	if strings.HasPrefix(string(existing), PointerLine) {
		return nil
	}
	content := PointerLine + "\n"
	if len(existing) > 0 {
		content += "\n" + string(existing)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write agents file: %w", err)
	}
	return nil
}
