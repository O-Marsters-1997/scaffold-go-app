package render

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
)

const (
	tmplSuffix   = ".tmpl"
	appendSuffix = ".append"
	leftDelim    = "[["
	rightDelim   = "]]"
	modeFile     = fs.FileMode(0o644)
	modeExec     = fs.FileMode(0o755)
	modeDir      = fs.FileMode(0o755)
)

// Data is the value every template in a layer renders against.
type Data struct {
	Name    string
	About   string
	Answers map[string]any
	Layers  []string
}

// Op is how a Write lands on disk.
type Op string

const (
	OpCreate Op = "create"
	OpAppend Op = "append"
)

// Write is one planned file change, relative to the target directory.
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

func (e ConflictError) Error() string {
	if e.Owner == "" {
		return fmt.Sprintf("layer %s: %s already exists", e.Layer, e.Path)
	}
	return fmt.Sprintf("layer %s: %s is already written by layer %s", e.Layer, e.Path, e.Owner)
}

// Plan computes the writes for layers in order without touching target.
func Plan(target fs.FS, layers []catalog.Layer, data Data) ([]Write, error) {
	var writes []Write
	owners := map[string]string{}
	appenders := map[string]string{}

	for _, l := range layers {
		err := fs.WalkDir(l.Files, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if p == "." && errors.Is(err, fs.ErrNotExist) {
					return fs.SkipAll
				}
				return err
			}
			if d.IsDir() {
				return nil
			}
			w, err := planFile(l, p, data)
			if err != nil {
				return fmt.Errorf("layer %s: %s: %w", l.Path, p, err)
			}
			if w.Op == OpAppend {
				if _, ok := owners[w.Path]; !ok {
					appenders[w.Path] = l.Path
				}
			}
			if w.Op == OpCreate {
				if owner, ok := appenders[w.Path]; ok {
					return ConflictError{Path: w.Path, Layer: l.Path, Owner: owner}
				}
				if owner, ok := owners[w.Path]; ok {
					return ConflictError{Path: w.Path, Layer: l.Path, Owner: owner}
				}
				if _, err := fs.Stat(target, w.Path); err == nil {
					return ConflictError{Path: w.Path, Layer: l.Path}
				} else if !errors.Is(err, fs.ErrNotExist) {
					return fmt.Errorf("stat %s: %w", w.Path, err)
				}
				owners[w.Path] = l.Path
			}
			writes = append(writes, w)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return writes, nil
}

func planFile(l catalog.Layer, src string, data Data) (Write, error) {
	content, err := fs.ReadFile(l.Files, src)
	if err != nil {
		return Write{}, fmt.Errorf("read: %w", err)
	}

	name := src
	if trimmed, ok := strings.CutSuffix(name, tmplSuffix); ok {
		name = trimmed
		if content, err = execute(src, string(content), data); err != nil {
			return Write{}, fmt.Errorf("render content: %w", err)
		}
	}
	op := OpCreate
	if trimmed, ok := strings.CutSuffix(name, appendSuffix); ok {
		name = trimmed
		op = OpAppend
	}
	rel, err := RenderPath(name, data)
	if err != nil {
		return Write{}, err
	}

	mode := modeFile
	if bytes.HasPrefix(content, []byte("#!")) {
		mode = modeExec
	}
	return Write{Path: rel, Op: op, Layer: l.Path, Mode: mode, Content: content}, nil
}

func RenderPath(p string, data Data) (string, error) {
	rendered, err := execute(p, p, data)
	if err != nil {
		return "", fmt.Errorf("render path: %w", err)
	}
	rel := path.Clean(string(rendered))
	if rel == "." || !fs.ValidPath(rel) {
		return "", fmt.Errorf("rendered path %q escapes the target", rendered)
	}
	return rel, nil
}

func execute(name, text string, data Data) ([]byte, error) {
	t, err := template.New(name).Delims(leftDelim, rightDelim).Option("missingkey=error").Parse(text)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Apply performs writes under dir in order, creating parent directories.
func Apply(dir string, writes []Write) error {
	for _, w := range writes {
		if err := applyOne(dir, w); err != nil {
			return fmt.Errorf("apply %s: %w", w.Path, err)
		}
	}
	return nil
}

func applyOne(dir string, w Write) (err error) {
	dest := filepath.Join(dir, filepath.FromSlash(w.Path))
	if err := os.MkdirAll(filepath.Dir(dest), modeDir); err != nil {
		return err
	}
	_, statErr := os.Stat(dest)
	existed := statErr == nil
	flags := os.O_WRONLY | os.O_CREATE
	if w.Op == OpAppend {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_EXCL
	}
	f, err := os.OpenFile(dest, flags, w.Mode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	if _, err := f.Write(w.Content); err != nil {
		return err
	}
	if existed {
		return nil
	}
	return os.Chmod(dest, w.Mode)
}
