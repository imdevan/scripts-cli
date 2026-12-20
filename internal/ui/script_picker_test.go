package ui

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/scripts-cli/internal/domain"
)

func testScripts() []domain.Script {
	return []domain.Script{
		{Name: "build", Source: domain.SourcePackageJSON, Command: "turbo run build",
			Calls: []domain.ScriptCall{{Runner: "turbo", Task: "build", AllWorkspaces: true, Runs: []domain.NestedScript{
				{Package: "web", Path: "apps/web", Command: "bun run prebuild && next build", Calls: []domain.ScriptCall{
					{Runner: "bun", Task: "prebuild", Runs: []domain.NestedScript{{Package: "web", Path: "apps/web", Command: "gen-types"}}},
				}},
			}}}},
		{Name: "dev", Source: domain.SourcePackageJSON, Command: "vite"},
		{Name: "test", Source: domain.SourceJust, Command: "go test ./...", Line: 2, EndLine: 3,
			Definition: []string{"test:", "\tgo test ./..."}},
		{Name: "docs-build", Source: domain.SourceJust, Command: "bun run build", Line: 5, EndLine: 6,
			Definition: []string{"docs-build:", "\tbun run build"}},
	}
}

func newTestPicker(focus string) ScriptPicker {
	theme := ThemeFromConfig(domain.DefaultConfig())
	m := NewScriptPicker(testScripts(), theme, ScriptPickerOptions{DefaultFocus: focus, PackageManager: "bun"})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return next.(ScriptPicker)
}

func press(m ScriptPicker, keys ...string) ScriptPicker {
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "up":
			msg = tea.KeyMsg{Type: tea.KeyUp}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		next, _ := m.Update(msg)
		m = next.(ScriptPicker)
	}
	return m
}

func selectedName(m ScriptPicker) string {
	if item, ok := m.list.SelectedItem().(ScriptItem); ok {
		return item.Script.Name
	}
	return ""
}

func TestPickerDefaultsToSearchFocus(t *testing.T) {
	m := newTestPicker(domain.FocusSearch)
	if m.focus != focusSearch {
		t.Fatalf("focus = %v, want search", m.focus)
	}
	m = newTestPicker(domain.FocusList)
	if m.focus != focusList {
		t.Fatalf("focus = %v, want list", m.focus)
	}
}

func TestPickerSearchSelectsBestMatchAndRuns(t *testing.T) {
	m := newTestPicker(domain.FocusSearch)
	m = press(m, "t", "s", "t")
	if got := selectedName(m); got != "test" {
		t.Fatalf("selected = %q, want test", got)
	}
	m = press(m, "enter")
	chosen, ok := m.Chosen()
	if !ok || chosen.Name != "test" {
		t.Fatalf("chosen = %+v, %v", chosen, ok)
	}
	if m.View() != "" {
		t.Fatal("expected the view to be cleared after choosing")
	}
}

func TestPickerArrowsMoveWhileSearching(t *testing.T) {
	m := newTestPicker(domain.FocusSearch)
	m = press(m, "down", "down")
	if got := selectedName(m); got != "test" {
		t.Fatalf("selected = %q, want test", got)
	}
	if m.search.Value() != "" {
		t.Fatalf("arrows should not edit the search, got %q", m.search.Value())
	}
	// j/k are typed into the search while it has focus.
	m = press(m, "j")
	if m.search.Value() != "j" {
		t.Fatalf("search = %q, want j", m.search.Value())
	}
}

func TestPickerToggleFocusAndListKeys(t *testing.T) {
	m := newTestPicker(domain.FocusSearch)
	m = press(m, "esc")
	if m.focus != focusList {
		t.Fatal("esc should focus the list")
	}
	m = press(m, "j", "j", "k", "j")
	if got := selectedName(m); got != "test" {
		t.Fatalf("selected = %q, want test", got)
	}
	m = press(m, "tab")
	if m.focus != focusSearch {
		t.Fatal("tab should focus the search")
	}
	m = press(m, "tab", "q")
	if _, ok := m.Chosen(); ok || !m.done {
		t.Fatal("q in the list should quit without choosing")
	}
}

func TestPickerHighlightsMatches(t *testing.T) {
	m := newTestPicker(domain.FocusSearch)
	m = press(m, "d", "b")
	if got := selectedName(m); got != "docs-build" {
		t.Fatalf("selected = %q, want docs-build", got)
	}
	matches := m.list.MatchesForItem(0)
	if len(matches) != 2 || matches[0] != 0 {
		t.Fatalf("matches = %v", matches)
	}
}

func TestPickerPreviewShowsTurboRuns(t *testing.T) {
	m := newTestPicker(domain.FocusSearch)
	view := m.View()
	for _, want := range []string{"turbo build", "all workspaces", "apps/web", "next build", "bun prebuild", "gen-types"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q:\n%s", want, view)
		}
	}
}

func newCopyPicker(closeOnCopy bool, copied *[]string) ScriptPicker {
	theme := ThemeFromConfig(domain.DefaultConfig())
	m := NewScriptPicker(testScripts(), theme, ScriptPickerOptions{
		DefaultFocus:   domain.FocusList,
		PackageManager: "bun",
		CopyText:       func(s domain.Script) string { return "bun run " + s.Name },
		Copy: func(text string) error {
			*copied = append(*copied, text)
			return nil
		},
		CloseOnCopy: closeOnCopy,
	})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return next.(ScriptPicker)
}

func TestPickerCopyClosesByDefault(t *testing.T) {
	var copied []string
	m := newCopyPicker(true, &copied)
	m = press(m, "j", "c")
	if len(copied) != 1 || copied[0] != "bun run dev" {
		t.Fatalf("copied = %v", copied)
	}
	if text, ok := m.Copied(); !ok || text != "bun run dev" || !m.done {
		t.Fatalf("Copied() = %q, %v; done = %v", text, ok, m.done)
	}
	if _, ok := m.Chosen(); ok {
		t.Fatal("copy should not choose a script to run")
	}
}

func TestPickerCopyStaysOpen(t *testing.T) {
	var copied []string
	m := newCopyPicker(false, &copied)
	m = press(m, "c")
	if len(copied) != 1 || m.done {
		t.Fatalf("copied = %v, done = %v", copied, m.done)
	}
	if _, ok := m.Copied(); ok {
		t.Fatal("Copied() should be empty when the picker stays open")
	}
	if !strings.Contains(m.View(), "copied bun run build") {
		t.Fatal("expected a copy notice in the view")
	}
	m = press(m, "j", "y")
	if len(copied) != 2 || copied[1] != "bun run dev" {
		t.Fatalf("y should copy too, copied = %v", copied)
	}
}

func TestPickerCopyTypesInSearch(t *testing.T) {
	var copied []string
	m := newCopyPicker(true, &copied)
	m = press(m, "tab", "c")
	if len(copied) != 0 || m.search.Value() != "c" {
		t.Fatalf("copied = %v, search = %q", copied, m.search.Value())
	}
}

func TestPickerOpenRunsEditorForSelectedScript(t *testing.T) {
	theme := ThemeFromConfig(domain.DefaultConfig())
	var opened []string
	m := NewScriptPicker(testScripts(), theme, ScriptPickerOptions{
		DefaultFocus: domain.FocusList,
		Open: func(s domain.Script) (*exec.Cmd, error) {
			opened = append(opened, s.Name)
			return exec.Command("true"), nil
		},
	})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = next.(ScriptPicker)
	m = press(m, "j")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	m = next.(ScriptPicker)
	if len(opened) != 1 || opened[0] != "dev" || cmd == nil {
		t.Fatalf("opened = %v, cmd nil = %v; want [dev] and an exec cmd", opened, cmd == nil)
	}
	if m.done {
		t.Fatal("open should keep the picker running")
	}
	next, _ = m.Update(editorClosedMsg{err: errors.New("boom")})
	if !strings.Contains(next.(ScriptPicker).View(), "open failed") {
		t.Fatal("expected an open failure notice")
	}
}

func TestPickerOpenTypesInSearch(t *testing.T) {
	m := newTestPicker(domain.FocusSearch)
	m = press(m, "o")
	if m.search.Value() != "o" {
		t.Fatalf("search = %q, want o", m.search.Value())
	}
}
