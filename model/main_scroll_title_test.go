package model

import (
	"strings"
	"testing"

	"github.com/anhoder/foxful-cli/symbol"
	"github.com/charmbracelet/x/ansi"
)

func TestScrollingTitleSeparatesWrappedText(t *testing.T) {
	previous := symbol.Current()
	symbol.Activate(symbol.Default(symbol.Unicode))
	t.Cleanup(func() { symbol.Activate(previous) })

	separator := symbol.Get(symbol.Separator)
	if separator == "" {
		t.Fatal("separator symbol is empty")
	}
	title := strings.Repeat("长标题abc", 10)
	const width = 24
	m := &Main{}
	seen := false
	for phase := int64(0); phase < 200 && !seen; phase++ {
		m.titleScrollPhase = phase
		view := ansi.Strip(m.scrollingTitle(title, width))
		if got := ansi.StringWidth(view); got != width {
			t.Fatalf("phase %d width = %d, want %d: %q", phase, got, width, view)
		}
		seen = strings.Contains(view, separator)
	}
	if !seen {
		t.Fatalf("wrapped title never showed separator %q", separator)
	}
}
