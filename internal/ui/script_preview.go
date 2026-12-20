package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"

	"github.com/scripts-cli/internal/domain"
)

// ScriptPreview shows what a script does in a scrollable viewport: a just
// recipe, make target, or task as written, or a package.json command with
// the workspace scripts its turbo tasks run.
type ScriptPreview struct {
	viewport viewport.Model
	styles   PickerStyles
	item     *ScriptItem
	// command is how the selected script is run, shown in the header.
	command func(domain.Script) string
	// location formats the defining file for the header.
	location func(string) string
	width    int
}

// NewScriptPreview creates an empty preview.
func NewScriptPreview(styles PickerStyles, command func(domain.Script) string, location func(string) string) ScriptPreview {
	return ScriptPreview{
		viewport: viewport.New(MinContentSize, MinContentSize),
		styles:   styles,
		command:  command,
		location: location,
	}
}

// SetSize sets the outer size of the preview, header included.
func (p *ScriptPreview) SetSize(width, height int) {
	p.width = max(width, MinContentSize)
	p.viewport.Width = p.width
	p.viewport.Height = max(height-PreviewHeaderRows, MinContentSize)
	p.render()
}

// SetItem shows a script; nil shows nothing.
func (p *ScriptPreview) SetItem(item *ScriptItem) {
	if item == nil && p.item == nil {
		return
	}
	if item != nil && p.item != nil && item.Script.File == p.item.Script.File && item.Script.Name == p.item.Script.Name {
		return
	}
	p.item = item
	p.render()
	p.viewport.GotoTop()
}

// ScrollDown scrolls n lines (negative scrolls up).
func (p *ScriptPreview) ScrollDown(n int) {
	if n < 0 {
		p.viewport.ScrollUp(-n)
		return
	}
	p.viewport.ScrollDown(n)
}

// HalfPage is half the viewport height.
func (p ScriptPreview) HalfPage() int {
	return max(p.viewport.Height/HalfPageDivisor, ScrollStep)
}

// View renders the header and the viewport.
func (p ScriptPreview) View() string {
	return p.header() + "\n" + p.viewport.View()
}

func (p ScriptPreview) header() string {
	clip := lipgloss.NewStyle().MaxWidth(p.width)
	if p.item == nil {
		return p.styles.Muted.Render(EmptyPreview) + strings.Repeat("\n", PreviewHeaderRows-1)
	}
	s := p.item.Script
	title := p.styles.Heading.Render(s.Name) + strings.Repeat(" ", ColumnGap) +
		p.styles.Badge(p.item.badgeKind()).Render(p.item.Badge)
	location := p.location(s.File)
	if s.Line > 0 {
		location += fmt.Sprintf(":%d", s.Line)
	}
	meta := GlyphCommand + p.command(s) + GlyphSeparator + location
	return clip.Render(title) + "\n" +
		clip.Render(p.styles.Muted.Render(meta)) + "\n" +
		p.styles.Muted.Render(strings.Repeat(GlyphRule, p.width))
}

func (p *ScriptPreview) render() {
	if p.item == nil {
		p.viewport.SetContent("")
		return
	}
	s := p.item.Script
	var content string
	switch s.Source {
	case domain.SourcePackageJSON:
		content = p.renderPackageScript(s)
	default:
		content = p.renderDefinition(s)
	}
	p.viewport.SetContent(content)
}

// renderDefinition shows the recipe as written, with line numbers and the
// header line marked.
func (p ScriptPreview) renderDefinition(s domain.Script) string {
	if len(s.Definition) == 0 {
		return p.styles.Text.Render(s.Command)
	}
	first := s.EndLine - len(s.Definition) + 1
	digits := len(fmt.Sprint(s.EndLine))
	lines := make([]string, len(s.Definition))
	for i, line := range s.Definition {
		n := first + i
		number := fmt.Sprintf("%*d", digits, n)
		line = strings.ReplaceAll(line, "\t", strings.Repeat(" ", TabWidth))
		if n == s.Line {
			lines[i] = p.styles.GutterMark.Render(number+GlyphGutterMark) + p.styles.Selected.Render(line)
		} else {
			lines[i] = p.styles.Muted.Render(number+GlyphGutterGap) + p.styles.Text.Render(line)
		}
	}
	return strings.Join(lines, "\n")
}

// renderPackageScript shows the command, then the scripts it calls as a
// tree: each call, the packages it runs in, their commands, and their own
// calls nested below.
func (p ScriptPreview) renderPackageScript(s domain.Script) string {
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Width(p.width).Inherit(p.styles.Text).Render(s.Command))
	p.renderCalls(&b, s.Calls, "", true)
	return b.String()
}

func (p ScriptPreview) renderCalls(b *strings.Builder, calls []domain.ScriptCall, prefix string, top bool) {
	for _, call := range calls {
		if top {
			b.WriteString("\n")
		}
		b.WriteString("\n" + p.styles.Muted.Render(prefix) + p.styles.Task.Render(call.Runner+" "+call.Task))
		if meta := callMeta(call); meta != "" {
			b.WriteString(p.styles.Muted.Render(GlyphSeparator + meta))
		}
		if len(call.Runs) == 0 {
			b.WriteString("\n" + p.styles.Muted.Render(prefix+Indent+NoScriptRuns))
			continue
		}
		for i, run := range call.Runs {
			branch, pipe := TreeBranch, TreePipe
			if i == len(call.Runs)-1 {
				branch, pipe = TreeLast, TreeGap
			}
			b.WriteString("\n" + p.styles.Muted.Render(prefix+branch) + p.styles.Workspace.Render(run.Path))
			if run.Package != "" {
				b.WriteString(p.styles.Muted.Render(GlyphSeparator + run.Package))
			}
			inner := prefix + pipe
			cmdWidth := max(p.width-lipgloss.Width(inner), MinContentSize)
			for _, line := range strings.Split(lipgloss.NewStyle().Width(cmdWidth).Render(run.Command), "\n") {
				b.WriteString("\n" + p.styles.Muted.Render(inner) + p.styles.Text.Render(line))
			}
			p.renderCalls(b, run.Calls, inner, false)
		}
	}
}

// callMeta describes where a call runs: its directory, workspace filters,
// and turbo dependsOn.
func callMeta(call domain.ScriptCall) string {
	var meta []string
	if call.Dir != "" {
		meta = append(meta, "cwd "+call.Dir)
	}
	if len(call.Filters) > 0 {
		meta = append(meta, "filter "+strings.Join(call.Filters, ", "))
	} else if call.AllWorkspaces {
		meta = append(meta, AllWorkspacesLabel)
	}
	if len(call.DependsOn) > 0 {
		meta = append(meta, "dependsOn "+strings.Join(call.DependsOn, ", "))
	}
	return strings.Join(meta, GlyphSeparator)
}
