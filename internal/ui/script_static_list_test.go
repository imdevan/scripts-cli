package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/scripts-cli/internal/domain"
)

func TestRenderScriptList(t *testing.T) {
	scripts := []domain.Script{
		{Name: "build", Source: domain.SourcePackageJSON, Command: "vite build"},
		{Name: "test-all", Source: domain.SourceJust, Description: "Run every test"},
	}
	out := ansi.Strip(RenderScriptList(scripts, NewPickerStyles(Theme{}), "bun", 0))
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), out)
	}
	if lines[0] != "build     bun   vite build" {
		t.Errorf("unexpected first line %q", lines[0])
	}
	if lines[1] != "test-all  just  Run every test" {
		t.Errorf("unexpected second line %q", lines[1])
	}
}

func TestRenderScriptListTruncates(t *testing.T) {
	scripts := []domain.Script{{Name: "build", Source: domain.SourceMake, Description: strings.Repeat("x", 100)}}
	out := ansi.Strip(RenderScriptList(scripts, NewPickerStyles(Theme{}), "bun", 20))
	if w := len([]rune(strings.TrimRight(out, "\n"))); w > 20 {
		t.Errorf("expected line width <= 20, got %d", w)
	}
}
