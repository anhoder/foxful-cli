package model

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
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

// TestOnlyFocusedLongTitleScrolls pins the rule that an overlong menu item
// title animates only while its row is selected or hovered.
func TestOnlyFocusedLongTitleScrolls(t *testing.T) {
	previous := symbol.Current()
	symbol.Activate(symbol.Default(symbol.Unicode))
	t.Cleanup(func() { symbol.Activate(previous) })

	longTitle := strings.Repeat("abcdefghij", 8) + "TAIL"
	otherTitle := strings.Repeat("klmnopqrst", 8) + "OTHER"
	for _, centered := range []bool{false, true} {
		t.Run(fmt.Sprintf("center=%t", centered), func(t *testing.T) {
			options := DefaultOptions()
			options.WhetherDisplayTitle = false
			options.DualColumn = false
			options.CenterEverything = centered
			options.MainMenu = &mockMenu{key: "scroll-focus", items: []MenuItem{
				{Title: longTitle},
				{Title: otherTitle},
			}}
			options.MainMenuTitle = &MenuItem{Title: "Main"}

			app := NewApp(options)
			app.windowWidth = 60
			app.windowHeight = 24
			main := NewMain(app, options)
			app.main = main
			_, _ = main.Update(tea.WindowSizeMsg{Width: 60, Height: 24}, app)

			row := func(index int) string {
				if centered {
					return ansi.Strip(main.formatEntry(&main.menuList[index], index, 40))
				}
				view, _ := main.menuItemView(app, index)
				return ansi.Strip(view)
			}

			before0, before1 := row(0), row(1)
			main.titleScrollPhase++
			after0, after1 := row(0), row(1)
			if before0 == after0 {
				t.Fatal("selected long title did not scroll")
			}
			if before1 != after1 {
				t.Fatalf("unfocused long title scrolled:\nbefore %q\nafter  %q", before1, after1)
			}

			main.hoveredMenuItemIdx = 1
			hovered := row(1)
			main.titleScrollPhase++
			hoveredNext := row(1)
			if hovered == hoveredNext {
				t.Fatal("hovered long title did not scroll")
			}
		})
	}
}
