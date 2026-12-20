package ui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/scripts-cli/internal/domain"
)

// ScriptItem adapts a domain.Script to a bubbles list item.
type ScriptItem struct {
	Script domain.Script
	// Badge is the short source label shown beside the name.
	Badge string
}

// Title is the script name.
func (i ScriptItem) Title() string { return i.Script.Name }

// Description is the doc comment, or the first line of the command.
func (i ScriptItem) Description() string {
	if i.Script.Description != "" {
		return i.Script.Description
	}
	return firstLine(strings.TrimSpace(i.Script.Command))
}

// FilterValue is the name only, so match positions line up with the
// rendered title.
func (i ScriptItem) FilterValue() string { return i.Script.Name }

// badgeKind maps a source to its badge style: package.json scripts share
// one style whatever their package manager; task runners are keyed by
// source.
func (i ScriptItem) badgeKind() string {
	if i.Script.Source == domain.SourcePackageJSON {
		return BadgePackage
	}
	return string(i.Script.Source)
}

// NewScriptItems wraps scripts as list items. Package.json scripts are
// badged with the package manager that runs them.
func NewScriptItems(scripts []domain.Script, packageManager string) []list.Item {
	items := make([]list.Item, len(scripts))
	for i, s := range scripts {
		badge := string(s.Source)
		if s.Source == domain.SourcePackageJSON {
			badge = packageManager
		}
		items[i] = ScriptItem{Script: s, Badge: badge}
	}
	return items
}

// scriptDelegate renders a script as a name with fuzzy matches highlighted
// and its source badge right-aligned, plus a description line unless the
// spacing is compact.
type scriptDelegate struct {
	styles   PickerStyles
	detailed bool
	spacing  int
}

func newScriptDelegate(styles PickerStyles, spacing string) scriptDelegate {
	switch spacing {
	case SpacingTight:
		return scriptDelegate{styles: styles, detailed: true, spacing: ItemSpacingNone}
	case SpacingSpace:
		return scriptDelegate{styles: styles, detailed: true, spacing: ItemSpacingSpace}
	default:
		return scriptDelegate{styles: styles, spacing: ItemSpacingNone}
	}
}

func (d scriptDelegate) Height() int {
	if d.detailed {
		return ItemHeightDetailed
	}
	return ItemHeightCompact
}

func (d scriptDelegate) Spacing() int                            { return d.spacing }
func (d scriptDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d scriptDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	si, ok := item.(ScriptItem)
	if !ok {
		return
	}
	selected := index == m.Index()
	width := m.Width()

	cursor, name, desc := d.styles.Muted.Render(GlyphNoCursor), d.styles.Text, d.styles.Description
	if selected {
		cursor, name, desc = d.styles.Cursor.Render(GlyphCursor), d.styles.Selected, d.styles.SelectedDesc
	}

	badge := d.styles.Badge(si.badgeKind()).Render(si.Badge)
	nameWidth := max(width-lipgloss.Width(cursor)-lipgloss.Width(badge)-ColumnGap, MinContentSize)
	title := highlightRunes(si.Title(), m.MatchesForItem(index), name, d.styles.Match)
	title = ansi.Truncate(title, nameWidth, GlyphEllipsis)
	gap := max(width-lipgloss.Width(cursor)-lipgloss.Width(title)-lipgloss.Width(badge), ColumnGap)
	line := cursor + title + strings.Repeat(" ", gap) + badge

	if d.detailed {
		descWidth := max(width-lipgloss.Width(GlyphNoCursor), MinContentSize)
		line += "\n" + GlyphNoCursor + desc.Render(ansi.Truncate(si.Description(), descWidth, GlyphEllipsis))
	}
	fmt.Fprint(w, line)
}

// highlightRunes renders text in base with the runes at indices styled
// with match on top.
func highlightRunes(text string, indices []int, base, match lipgloss.Style) string {
	if len(indices) == 0 {
		return base.Render(text)
	}
	return lipgloss.StyleRunes(text, indices, match.Inherit(base).Inline(true), base.Inline(true))
}

func firstLine(s string) string {
	if idx := strings.IndexByte(s, '\n'); idx >= 0 {
		return s[:idx]
	}
	return s
}
