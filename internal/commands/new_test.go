package commands

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/O-Marsters-1997/scaffold-go-app/internal/catalog"
)

func TestSelectLayers(t *testing.T) {
	c := &catalog.Catalog{Presets: map[string]catalog.Preset{"api": {Layers: []string{"go"}}}}
	tests := []struct {
		name   string
		preset string
		extra  []string
		want   []string
	}{
		{name: "preset only", preset: "api", want: []string{"go"}},
		{name: "layers only", extra: []string{"a", "b"}, want: []string{"a", "b"}},
		{name: "preset plus layers", preset: "api", extra: []string{"x"}, want: []string{"go", "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := selectLayers(c, tt.preset, tt.extra)
			if err != nil {
				t.Fatalf("selectLayers() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("selectLayers() (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSelectLayersErrors(t *testing.T) {
	c := &catalog.Catalog{}
	tests := []struct {
		name   string
		preset string
		want   error
	}{
		{name: "neither", want: errNoLayers},
		{name: "unknown preset", preset: "nope", want: catalog.ErrUnknownPreset},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := selectLayers(c, tt.preset, nil); !errors.Is(err, tt.want) {
				t.Errorf("selectLayers() error = %v, want %v", err, tt.want)
			}
		})
	}
}
