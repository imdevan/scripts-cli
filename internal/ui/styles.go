package ui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/scripts-cli/internal/domain"
)

// PickerStyles are the styles the script picker renders with, all derived
// from the theme.
type PickerStyles struct {
	Pane          lipgloss.Style
	Text          lipgloss.Style
	Muted         lipgloss.Style
	Heading       lipgloss.Style
	Selected      lipgloss.Style
	Cursor        lipgloss.Style
	Match         lipgloss.Style
	Description   lipgloss.Style
	SelectedDesc  lipgloss.Style
	PromptActive  lipgloss.Style
	PromptBlurred lipgloss.Style
	Status        lipgloss.Style
	Task          lipgloss.Style
	Workspace     lipgloss.Style
	GutterMark    lipgloss.Style
	HelpKey       lipgloss.Style
	HelpDesc      lipgloss.Style
	Help          lipgloss.Style
	badges        map[string]lipgloss.Style
	badgeDefault  lipgloss.Style
}

// Badge keys for Badge.
const (
	BadgeJust    = string(domain.SourceJust)
	BadgeMake    = string(domain.SourceMake)
	BadgeTask    = string(domain.SourceTask)
	BadgeMoon    = string(domain.SourceMoon)
	BadgeMise    = string(domain.SourceMise)
	BadgePackage = "package"
)

// NewPickerStyles builds the picker styles from a theme.
func NewPickerStyles(theme Theme) PickerStyles {
	text := lipgloss.NewStyle().Foreground(theme.Text)
	muted := lipgloss.NewStyle().Foreground(theme.Muted)
	return PickerStyles{
		Pane: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Border).
			Padding(PanePaddingY, PanePaddingX),
		Text:          text,
		Muted:         muted,
		Heading:       lipgloss.NewStyle().Foreground(theme.Headings).Bold(true),
		Selected:      lipgloss.NewStyle().Foreground(theme.TextHighlight).Bold(true),
		Cursor:        lipgloss.NewStyle().Foreground(theme.Primary).Bold(true),
		Match:         lipgloss.NewStyle().Foreground(theme.Match).Bold(true).Underline(true),
		Description:   muted,
		SelectedDesc:  lipgloss.NewStyle().Foreground(theme.DescriptionHighlight),
		PromptActive:  lipgloss.NewStyle().Foreground(theme.Secondary),
		PromptBlurred: muted,
		Status:        muted,
		Task:          lipgloss.NewStyle().Foreground(theme.Primary).Bold(true),
		Workspace:     lipgloss.NewStyle().Foreground(theme.Secondary),
		GutterMark:    lipgloss.NewStyle().Foreground(theme.Primary).Bold(true),
		HelpKey:       lipgloss.NewStyle().Foreground(theme.Secondary),
		HelpDesc:      muted,
		Help:          lipgloss.NewStyle().PaddingLeft(HelpPaddingLeft),
		badges: map[string]lipgloss.Style{
			BadgeJust:    lipgloss.NewStyle().Foreground(theme.Tags),
			BadgePackage: lipgloss.NewStyle().Foreground(theme.Flags),
			BadgeMake:    lipgloss.NewStyle().Foreground(theme.Primary),
			BadgeTask:    lipgloss.NewStyle().Foreground(theme.Secondary),
			BadgeMoon:    lipgloss.NewStyle().Foreground(theme.DescriptionHighlight),
			BadgeMise:    lipgloss.NewStyle().Foreground(theme.TextHighlight),
		},
		badgeDefault: muted,
	}
}

// Badge returns the style for a source badge.
func (s PickerStyles) Badge(kind string) lipgloss.Style {
	if style, ok := s.badges[kind]; ok {
		return style
	}
	return s.badgeDefault
}
