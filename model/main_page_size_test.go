package model

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func newPageSizeTestMain(t *testing.T, options *Options) *Main {
	t.Helper()
	app := NewApp(options)
	main := NewMain(app, options)
	app.main = main
	return main
}

func TestMenuPageSizeYieldsRowsToBottomArea(t *testing.T) {
	items := make([]MenuItem, 20)
	for i := range items {
		items[i] = MenuItem{Title: "item"}
	}

	options := DefaultOptions()
	options.DynamicRowCount = false
	options.DualColumn = false
	options.MainMenu = &mockMenu{key: "page-size", items: items}
	options.MainMenuTitle = &MenuItem{Title: "Main"}
	main := newPageSizeTestMain(t, options)
	app := main.app

	_, _ = main.Update(tea.WindowSizeMsg{Width: 80, Height: 24}, app)
	if got, want := main.PageSize(), 3; got != want {
		t.Fatalf("page size at 80x24 = %d, want %d (24 - menuStartRow 8 - bottom 13)", got, want)
	}

	_, _ = main.Update(tea.WindowSizeMsg{Width: 80, Height: 40}, app)
	if got, want := main.PageSize(), 10; got != want {
		t.Fatalf("page size at 80x40 = %d, want fixed %d", got, want)
	}

	_, _ = main.Update(tea.WindowSizeMsg{Width: 80, Height: 14}, app)
	if got, want := main.PageSize(), 1; got != want {
		t.Fatalf("page size at 80x14 = %d, want floor of %d", got, want)
	}
}

func TestMenuPageSizeHonorsBottomHeightAndColumns(t *testing.T) {
	items := make([]MenuItem, 40)
	for i := range items {
		items[i] = MenuItem{Title: "item"}
	}

	options := DefaultOptions()
	options.MainMenu = &mockMenu{key: "page-size", items: items}
	options.MainMenuTitle = &MenuItem{Title: "Main"}
	options.BottomHeight = 15
	options.DynamicRowCount = true
	main := newPageSizeTestMain(t, options)
	app := main.app

	_, _ = main.Update(tea.WindowSizeMsg{Width: 80, Height: 24}, app)
	// (24 - 8 - 15) rows * 2 dual columns
	if got, want := main.PageSize(), 2; got != want {
		t.Fatalf("dynamic page size at 80x24 = %d, want %d", got, want)
	}

	_, _ = main.Update(tea.WindowSizeMsg{Width: 120, Height: 40}, app)
	// (40 - 13 - 15) rows * 2 columns
	if got, want := main.PageSize(), 24; got != want {
		t.Fatalf("dynamic page size at 120x40 = %d, want %d", got, want)
	}
}

func TestMenuPageSizeShrinkFollowsSelection(t *testing.T) {
	items := make([]MenuItem, 20)
	for i := range items {
		items[i] = MenuItem{Title: "item"}
	}

	options := DefaultOptions()
	options.DualColumn = false
	options.MainMenu = &mockMenu{key: "page-size", items: items}
	options.MainMenuTitle = &MenuItem{Title: "Main"}
	main := newPageSizeTestMain(t, options)
	app := main.app

	main.selectedIndex = 9
	main.menuCurPage = 1
	_, _ = main.Update(tea.WindowSizeMsg{Width: 80, Height: 24}, app)

	if got, want := main.PageSize(), 3; got != want {
		t.Fatalf("page size = %d, want %d", got, want)
	}
	if got, want := main.CurPage(), 4; got != want {
		t.Fatalf("current page = %d, want %d for selected index 9", got, want)
	}
}

func TestMenuSingleItemPageRendersIndex(t *testing.T) {
	options := DefaultOptions()
	options.DualColumn = false
	options.DynamicRowCount = true
	options.BottomHeight = 20
	options.MainMenu = &mockMenu{key: "single", items: []MenuItem{{Title: "item"}, {Title: "other"}}}
	options.MainMenuTitle = &MenuItem{Title: "Main"}
	main := newPageSizeTestMain(t, options)
	app := main.app
	app.windowWidth = 80
	app.windowHeight = 16

	_, _ = main.Update(tea.WindowSizeMsg{Width: 80, Height: 16}, app)
	if got, want := main.PageSize(), 1; got != want {
		t.Fatalf("page size = %d, want %d", got, want)
	}

	view := ansi.Strip(main.View(app))
	if strings.Contains(view, "%!") {
		t.Fatalf("menu view contains a Sprintf error: %q", view)
	}
	if !strings.Contains(view, "=> 0. item") {
		t.Fatalf("menu view missing index: %q", view)
	}
}

func TestComputeTitleStartRowKeepsGap(t *testing.T) {
	options := DefaultOptions()
	options.WhetherDisplayTitle = false
	app := NewApp(options)
	main := NewMain(app, options)

	for _, start := range []int{2, 3, 4, 5, 8} {
		main.menuStartRow = start
		if got := main.computeTitleStartRow(); got < 2 {
			t.Fatalf("titleStartRow for menuStartRow %d = %d, want at least 2", start, got)
		}
	}
}

type resizeHookPage struct{}

func (*resizeHookPage) IgnoreQuitKeyMsg(tea.KeyMsg) bool       { return false }
func (*resizeHookPage) Type() PageType                         { return "resize-hook" }
func (p *resizeHookPage) Update(tea.Msg, *App) (Page, tea.Cmd) { return p, nil }
func (*resizeHookPage) View(*App) string                       { return "" }
func (*resizeHookPage) Msg() tea.Msg                           { return nil }

func TestAppResizeHookAndMainSync(t *testing.T) {
	options := DefaultOptions()
	options.MainMenu = &mockMenu{key: "resize-hook", items: []MenuItem{{Title: "a"}, {Title: "b"}}}
	options.MainMenuTitle = &MenuItem{Title: "Main"}

	var gotWidth, gotHeight int
	options.WindowResizeHook = func(w, h int) {
		gotWidth, gotHeight = w, h
	}

	app := NewApp(options)
	app.main = NewMain(app, options)
	app.setPage(&resizeHookPage{})

	_, _ = app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	if gotWidth != 80 || gotHeight != 24 {
		t.Fatalf("resize hook = %dx%d, want 80x24", gotWidth, gotHeight)
	}
	if got, want := app.Main().MenuStartColumn(), 16; got != want {
		t.Fatalf("Main MenuStartColumn = %d, want %d while custom page is active", got, want)
	}
}
