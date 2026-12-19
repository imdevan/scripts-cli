package ui

import "github.com/charmbracelet/lipgloss"

// SplitLayout renders two bordered panes side by side. Sizes are outer
// dimensions, borders included.
type SplitLayout struct {
	Width  int
	Height int
	// LeftRatio is the share of the width given to the left pane (0–1).
	LeftRatio float64
	// LeftMin and LeftMax clamp the left pane's outer width.
	LeftMin, LeftMax int
	Pane             lipgloss.Style
}

// NewSplitLayout returns a layout using the layout tokens.
func NewSplitLayout(pane lipgloss.Style) SplitLayout {
	return SplitLayout{LeftRatio: SplitLeftRatio, LeftMin: SplitLeftMin, LeftMax: SplitLeftMax, Pane: pane}
}

// ShouldSplit reports whether a breakpoint is wide enough for two panes.
func ShouldSplit(bp Breakpoint) bool {
	return bp >= BreakpointLG
}

// widths returns the outer width of each pane.
func (s SplitLayout) widths() (left, right int) {
	left = int(float64(s.Width) * s.LeftRatio)
	left = max(left, s.LeftMin)
	left = min(left, s.LeftMax, s.Width/SplitMaxLeftShare)
	return left, s.Width - left
}

// ContentSizes returns the inner width of each pane and the shared inner
// height, after borders and padding.
func (s SplitLayout) ContentSizes() (leftWidth, rightWidth, height int) {
	left, right := s.widths()
	h := s.Pane.GetHorizontalFrameSize()
	return max(left-h, MinContentSize), max(right-h, MinContentSize), max(s.Height-s.Pane.GetVerticalFrameSize(), MinContentSize)
}

// Render joins the two pane contents horizontally inside bordered frames.
func (s SplitLayout) Render(left, right string) string {
	lw, rw, h := s.ContentSizes()
	return lipgloss.JoinHorizontal(lipgloss.Top, s.frame(left, lw, h), s.frame(right, rw, h))
}

// RenderSingle renders one full-width pane with the same frame.
func (s SplitLayout) RenderSingle(content string) string {
	w, h := s.SingleContentSize()
	return s.frame(content, w, h)
}

// SingleContentSize returns the inner size of a full-width pane.
func (s SplitLayout) SingleContentSize() (width, height int) {
	return max(s.Width-s.Pane.GetHorizontalFrameSize(), MinContentSize), max(s.Height-s.Pane.GetVerticalFrameSize(), MinContentSize)
}

// frame renders content in a pane of the given inner size. Overflow is
// clipped first so the border always closes.
func (s SplitLayout) frame(content string, width, height int) string {
	clipped := lipgloss.NewStyle().MaxWidth(width).MaxHeight(height).Render(content)
	return s.Pane.
		Width(width + s.Pane.GetHorizontalPadding()).
		Height(height + s.Pane.GetVerticalPadding()).
		Render(clipped)
}
