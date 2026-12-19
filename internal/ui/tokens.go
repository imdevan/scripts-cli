package ui

// Layout tokens: every size the picker uses, in terminal cells/rows.
const (
	// DefaultWidth and DefaultHeight size the picker before the terminal
	// reports its size.
	DefaultWidth  = 80
	DefaultHeight = 24
	// InlineMaxHeight caps the inline picker's height.
	InlineMaxHeight = 20
	// InlineReservedRows are left free below the inline picker for the cursor.
	InlineReservedRows = 1
	// MinBodyHeight is the smallest pane height, borders included.
	MinBodyHeight = 6
	// MinContentSize is the smallest width or height given to any content.
	MinContentSize = 1

	// SplitLeftRatio is the share of the width given to the list pane.
	SplitLeftRatio = 0.4
	// SplitLeftMin and SplitLeftMax clamp the list pane's outer width.
	SplitLeftMin = 24
	SplitLeftMax = 48
	// SplitMaxLeftShare keeps the list pane at most 1/n of the width.
	SplitMaxLeftShare = 2
	// PanePaddingX is the horizontal padding inside each pane.
	PanePaddingX = 1
	// PanePaddingY is the vertical padding inside each pane.
	PanePaddingY = 0

	// PickerHeaderRows are the search and status lines above the list.
	PickerHeaderRows = 2
	// PreviewHeaderRows are the title, location, and rule above the preview.
	PreviewHeaderRows = 3
	// TabWidth is how many spaces a tab expands to in the preview.
	TabWidth = 4
	// ColumnGap separates a list item's name from its badge.
	ColumnGap = 2
	// HelpPaddingLeft indents the key help.
	HelpPaddingLeft = 1
	// HalfPageDivisor turns the preview height into a half-page scroll.
	HalfPageDivisor = 2
	// ScrollStep is how many lines one preview scroll moves.
	ScrollStep = 1
	// FirstItem is the index of the first list item.
	FirstItem = 0
)

// List item heights and spacing per list_spacing value.
const (
	ItemHeightCompact  = 1
	ItemHeightDetailed = 2
	ItemSpacingNone    = 0
	ItemSpacingSpace   = 1
)

// list_spacing values.
const (
	SpacingCompact = "compact"
	SpacingTight   = "tight"
	SpacingSpace   = "space"
)

// Glyph tokens.
const (
	GlyphPrompt     = "❯ "
	GlyphCursor     = "▌ "
	GlyphNoCursor   = "  "
	GlyphRule       = "─"
	GlyphEllipsis   = "…"
	GlyphCommand    = "$ "
	GlyphSeparator  = " · "
	GlyphGutterMark = " ▌"
	GlyphGutterGap  = "  "
	TreeBranch      = "├─ "
	TreeLast        = "└─ "
	TreePipe        = "│  "
	TreeGap         = "   "
	Indent          = "  "
)

// Text tokens.
const (
	SearchPlaceholder  = "search scripts"
	EmptyPreview       = "Nothing selected"
	NoScriptRuns       = "no package defines this script"
	AllWorkspacesLabel = "all workspaces"
)
