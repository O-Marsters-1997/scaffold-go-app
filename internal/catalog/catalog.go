package catalog

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	presetsFile  = "presets.yaml"
	layersDir    = "layers"
	layerFile    = "layer.yaml"
	layerFilesAt = "files"
)

type Catalog struct {
	Ref     string
	Layers  map[string]Layer
	Presets map[string]Preset
}

type Example struct {
	Path string `yaml:"path"`
	Note string `yaml:"note"`
}

type Layer struct {
	Path      string
	Requires  []string
	Questions []Question
	Skills    []string
	Post      []string
	Examples  []Example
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

	ErrUnknownExample = errors.New("example path matches no file in the layer")
)

type layerManifest struct {
	Requires  []string   `yaml:"requires"`
	Questions []Question `yaml:"questions"`
	Skills    []string   `yaml:"skills"`
	Post      []string   `yaml:"post"`
	Examples  []Example  `yaml:"examples"`
}

type presetManifest struct {
	Description string   `yaml:"description"`
	Layers      []string `yaml:"layers"`
}

func Load(fsys fs.FS, ref string) (*Catalog, error) {
	c := &Catalog{
		Ref:     ref,
		Layers:  map[string]Layer{},
		Presets: map[string]Preset{},
	}

	if err := c.loadLayers(fsys); err != nil {
		return nil, err
	}
	if err := c.loadPresets(fsys); err != nil {
		return nil, err
	}
	for _, name := range slices.Sorted(maps.Keys(c.Layers)) {
		if _, err := c.Resolve([]string{name}); err != nil {
			return nil, fmt.Errorf("layer %s: %w", name, err)
		}
	}
	return c, nil
}

func (c *Catalog) loadLayers(fsys fs.FS) error {
	err := fs.WalkDir(fsys, layersDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && p == layersDir {
				return nil
			}
			return err
		}
		if d.IsDir() && d.Name() == layerFilesAt {
			if _, err := fs.Stat(fsys, path.Join(path.Dir(p), layerFile)); err == nil {
				return fs.SkipDir
			}
		}
		if d.IsDir() || d.Name() != layerFile || path.Dir(p) == layersDir {
			return nil
		}
		layer, err := loadLayer(fsys, p, path.Dir(p))
		if err != nil {
			return err
		}
		c.Layers[layer.Path] = layer
		return nil
	})
	if err != nil {
		return fmt.Errorf("load layers: %w", err)
	}
	return nil
}

func loadLayer(fsys fs.FS, manifestPath, dir string) (Layer, error) {
	name := strings.TrimPrefix(dir, layersDir+"/")
	data, err := fs.ReadFile(fsys, manifestPath)
	if err != nil {
		return Layer{}, fmt.Errorf("read layer %s: %w", name, err)
	}
	var m layerManifest
	if err := decodeStrict(data, &m); err != nil {
		return Layer{}, fmt.Errorf("parse layer %s: %w", name, err)
	}
	for _, q := range m.Questions {
		if err := q.validate(); err != nil {
			return Layer{}, fmt.Errorf("layer %s: %w", name, err)
		}
	}
	files, err := fs.Sub(fsys, path.Join(dir, layerFilesAt))
	if err != nil {
		return Layer{}, fmt.Errorf("open files of layer %s: %w", name, err)
	}
	for _, e := range m.Examples {
		if !exampleExists(files, e.Path) {
			return Layer{}, fmt.Errorf("layer %s: %w: %s", name, ErrUnknownExample, e.Path)
		}
	}
	return Layer{
		Path:      name,
		Requires:  m.Requires,
		Questions: m.Questions,
		Skills:    m.Skills,
		Post:      m.Post,
		Examples:  m.Examples,
		Files:     files,
	}, nil
}

func exampleExists(files fs.FS, p string) bool {
	if p == "" {
		return false
	}
	for _, suffix := range []string{"", ".tmpl", ".append", ".append.tmpl"} {
		if info, err := fs.Stat(files, p+suffix); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

func (q Question) validate() error {
	if q.Name == "" {
		return errors.New("question has no name")
	}
	switch q.Kind {
	case KindString, KindBool:
		return nil
	case KindChoice:
		if len(q.Choices) == 0 {
			return fmt.Errorf("question %q: choice kind needs choices", q.Name)
		}
		return nil
	default:
		return fmt.Errorf("question %q: unknown kind %q", q.Name, q.Kind)
	}
}

func (c *Catalog) loadPresets(fsys fs.FS) error {
	data, err := fs.ReadFile(fsys, presetsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", presetsFile, err)
	}
	var m map[string]presetManifest
	if err := decodeStrict(data, &m); err != nil {
		return fmt.Errorf("parse %s: %w", presetsFile, err)
	}
	for name, p := range m {
		for _, l := range p.Layers {
			if _, ok := c.Layers[l]; !ok {
				return fmt.Errorf("preset %s: %w: %s", name, ErrUnknownLayer, l)
			}
		}
		c.Presets[name] = Preset{Name: name, Description: p.Description, Layers: p.Layers}
	}
	return nil
}

func decodeStrict(data []byte, v any) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func (c *Catalog) Resolve(names []string) ([]Layer, error) {
	var out []Layer
	done := map[string]bool{}
	var stack []string

	var visit func(name string) error
	visit = func(name string) error {
		if done[name] {
			return nil
		}
		if i := slices.Index(stack, name); i >= 0 {
			cycle := append(slices.Clone(stack[i:]), name)
			return fmt.Errorf("%w: %s", ErrRequiresCycle, strings.Join(cycle, " -> "))
		}
		l, ok := c.Layers[name]
		if !ok {
			return fmt.Errorf("%w: %s", ErrUnknownLayer, name)
		}
		stack = append(stack, name)
		for _, r := range l.Requires {
			if err := visit(r); err != nil {
				return err
			}
		}
		stack = stack[:len(stack)-1]
		done[name] = true
		out = append(out, l)
		return nil
	}

	for _, n := range names {
		if err := visit(n); err != nil {
			return nil, err
		}
	}
	return out, nil
}
