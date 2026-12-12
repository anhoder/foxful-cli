package symbol

import (
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

func TestPresetsCompleteAndASCIIPrintable(t *testing.T) {
	for _, preset := range []Preset{Unicode, NerdFont, ASCII} {
		for _, definition := range Definitions() {
			value := For(preset, definition.Key)
			if value == "" {
				t.Errorf("%s key %s has no display value", preset, definition.Name)
			}
			if preset == ASCII {
				for _, r := range value {
					if r < ' ' || r > '~' {
						t.Errorf("ASCII key %s contains %U", definition.Name, r)
					}
				}
			}
		}
	}
}

func TestStructuralCellsRemainOneColumn(t *testing.T) {
	keys := []Key{Up, Down, Vertical, Horizontal,
		ProgressFull, ProgressEmpty, Dot, ScrollTrack, ScrollThumb, Resize,
		CornerTopLeft, CornerTopRight, CornerBottomLeft, CornerBottomRight,
		JunctionLeft, JunctionRight, JunctionTop, JunctionBottom, JunctionMiddle,
		InputPrompt, Particle, ScrollUp, ScrollDown, TabNotchLeft, TabNotchRight}
	for _, preset := range []Preset{Unicode, NerdFont, ASCII} {
		for _, key := range keys {
			value := For(preset, key)
			if utf8.RuneCountInString(value) != 1 || ansi.StringWidth(value) != 1 {
				t.Errorf("%s primitive %s is not one rune and one cell: %q", preset, key.Name(), value)
			}
		}
		for _, key := range []Key{SpinnerFrames, MatrixFrames, GlitchFrames} {
			for _, r := range For(preset, key) {
				if ansi.StringWidth(string(r)) != 1 {
					t.Errorf("%s animation %s contains non-cell frame %U", preset, key.Name(), r)
				}
			}
		}
	}
}

func TestParsePresetNames(t *testing.T) {
	for input, want := range map[string]Preset{
		"": NerdFont, " Unicode ": Unicode, "ASCII": ASCII,
		"Nerd Font": NerdFont, "NERD-FONT": NerdFont, "nerdfont": NerdFont,
	} {
		got, err := ParsePreset(input)
		if err != nil || got != want {
			t.Errorf("ParsePreset(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
	if _, err := ParsePreset("emoji"); err == nil {
		t.Error("unknown preset must report a configuration error")
	}
}
