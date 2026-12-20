package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/scripts-cli/internal/domain"
)

// RenderScriptList renders scripts as a plain, non-interactive list: one
// line per script with its name, source badge, and description in aligned
// columns. width caps each line; 0 means no cap.
func RenderScriptList(scripts []domain.Script, styles PickerStyles, packageManager string, width int) string {
	items := NewScriptItems(scripts, packageManager)

	nameWidth, badgeWidth := 0, 0
	for _, it := range items {
		si := it.(ScriptItem)
		nameWidth = max(nameWidth, lipgloss.Width(si.Title()))
		badgeWidth = max(badgeWidth, lipgloss.Width(si.Badge))
	}

	gap := strings.Repeat(" ", ColumnGap)
	var b strings.Builder
	for _, it := range items {
		si := it.(ScriptItem)
		name := styles.Text.Render(si.Title()) + strings.Repeat(" ", nameWidth-lipgloss.Width(si.Title()))
		badge := styles.Badge(si.badgeKind()).Render(si.Badge) + strings.Repeat(" ", badgeWidth-lipgloss.Width(si.Badge))
		line := name + gap + badge
		if desc := si.Description(); desc != "" {
			line += gap + styles.Description.Render(desc)
		}
		line = strings.TrimRight(line, " ")
		if width > 0 {
			line = ansi.Truncate(line, width, GlyphEllipsis)
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}
