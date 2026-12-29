package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/corygyarmathy/typist/internal/openapi"
)

// The terminal codes are written out rather than built from the styles, so a
// style given the wrong colour fails here.
func TestKeyStyle(t *testing.T) {
	const (
		plain  = "e"
		faint  = "\x1b[2me\x1b[m"
		red    = "\x1b[31me\x1b[m"
		green  = "\x1b[32me\x1b[m"
		yellow = "\x1b[33me\x1b[m"
	)

	tests := []struct {
		name string
		keys map[string]openapi.ItemScore
		want string
	}{
		{name: "locked", keys: nil, want: faint},
		{name: "unlocked but not practised", keys: map[string]openapi.ItemScore{"e": {}}, want: plain},
		// Samples says whether a key was practised, not the score. The engine
		// is unlikely to produce a 0 here, but the API allows one.
		{name: "practised with a score of zero", keys: map[string]openapi.ItemScore{"e": {Samples: 5}}, want: red},
		{name: "just below getting there", keys: map[string]openapi.ItemScore{"e": {Samples: 5, Score: 0.59}}, want: red},
		{name: "getting there starts at 0.60", keys: map[string]openapi.ItemScore{"e": {Samples: 5, Score: 0.60}}, want: yellow},
		{name: "just below strong", keys: map[string]openapi.ItemScore{"e": {Samples: 5, Score: 0.84}}, want: yellow},
		// The engine counts a key at exactly its unlock threshold as passing.
		{name: "strong starts at 0.85", keys: map[string]openapi.ItemScore{"e": {Samples: 5, Score: 0.85}}, want: green},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := keyStyle(openapi.Competency{Keys: tt.keys}, "e").Render("e")
			if got != tt.want {
				t.Errorf("rendered key = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRenderHeatmapDrawsTheKeyboard(t *testing.T) {
	got := ansi.Strip(renderHeatmap(openapi.Competency{}))

	const want = "q w e r t y u i o p \n a s d f g h j k l \n  z x c v b n m \n"
	if !strings.HasPrefix(got, want) {
		t.Errorf("renderHeatmap() = %q, want it to start with %q", got, want)
	}
}
