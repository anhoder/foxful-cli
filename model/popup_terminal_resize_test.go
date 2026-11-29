package model

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/anhoder/foxful-cli/style"
)

func terminalAwarePopupSize(w, h int) (int, int) {
	width := w * 70 / 100
	width = max(width, 40)
	width = min(width, 120)
	height := max(h*80/100, 10)
	return width, height
}

func TestPopupResizeFuncTracksTerminal(t *testing.T) {
	popup, err := NewPopup(PopupSpec{
		Content:    "hello",
		MaxWidth:   56,
		MaxHeight:  19,
		ResizeFunc: terminalAwarePopupSize,
	})
	if err != nil {
		t.Fatalf("NewPopup() error = %v", err)
	}
	styles := style.NewStyleSet(style.DefaultDarkTheme()).Popup

	popup.SetTermSize(80, 24)
	if popup.maxWidth != 56 || popup.maxHeight != 19 {
		t.Fatalf("size at 80x24 = %dx%d, want 56x19", popup.maxWidth, popup.maxHeight)
	}

	popup.SetTermSize(160, 48)
	if popup.maxWidth != 112 || popup.maxHeight != 38 {
		t.Fatalf("size at 160x48 = %dx%d, want 112x38", popup.maxWidth, popup.maxHeight)
	}
	if got := lipgloss.Width(popup.render(styles).content); got != 112 {
		t.Fatalf("rendered width = %d, want 112", got)
	}

	popup.SetTermSize(200, 50)
	if popup.maxWidth != 120 {
		t.Fatalf("width at 200x50 = %d, want capped 120", popup.maxWidth)
	}
}

func TestPopupClampsToNarrowTerminalAndRestores(t *testing.T) {
	popup, err := NewPopup(PopupSpec{
		Content:   "hello",
		MaxWidth:  100,
		MaxHeight: 20,
	})
	if err != nil {
		t.Fatalf("NewPopup() error = %v", err)
	}
	styles := style.NewStyleSet(style.DefaultDarkTheme()).Popup

	popup.SetTermSize(60, 10)
	rendered := popup.render(styles)
	if got := lipgloss.Width(rendered.content); got > 60 {
		t.Fatalf("rendered width = %d, want <= 60 on a narrow terminal", got)
	}
	if got := lipgloss.Height(rendered.content); got > 10 {
		t.Fatalf("rendered height = %d, want <= 10 on a short terminal", got)
	}

	popup.SetTermSize(200, 40)
	rendered = popup.render(styles)
	if got := lipgloss.Width(rendered.content); got != 100 {
		t.Fatalf("rendered width after growing = %d, want configured 100", got)
	}
}

func TestMarkdownPopupRewrapsOnTerminalResize(t *testing.T) {
	popup, err := NewMarkdownPopup(MarkdownPopupSpec{
		MarkdownContent: "aaaa bbbb cccc dddd eeee ffff gggg hhhh iiii jjjj",
		MaxWidth:        56,
		ResizeFunc:      terminalAwarePopupSize,
	})
	if err != nil {
		t.Fatalf("NewMarkdownPopup() error = %v", err)
	}

	popup.SetTermSize(80, 24)
	wrap80 := popup.markdownMeta.wrapWidth
	if want := 56 - popupFrameHorizontalOverhead; wrap80 != want {
		t.Fatalf("markdown wrap width at 80x24 = %d, want %d", wrap80, want)
	}

	popup.SetTermSize(160, 48)
	wrap160 := popup.markdownMeta.wrapWidth
	if want := 112 - popupFrameHorizontalOverhead; wrap160 != want {
		t.Fatalf("markdown wrap width at 160x48 = %d, want %d", wrap160, want)
	}
	if wrap160 <= wrap80 {
		t.Fatalf("markdown wrap width did not grow: %d -> %d", wrap80, wrap160)
	}
	rendered := popup.render(style.NewStyleSet(style.DefaultDarkTheme()).Popup)
	if got := lipgloss.Width(rendered.content); got > 112 {
		t.Fatalf("rendered width after rewrap = %d, want <= 112", got)
	}
}
