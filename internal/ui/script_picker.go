package ui

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/scripts-cli/internal/domain"
)

// ScriptPickerOptions configures the script picker.
type ScriptPickerOptions struct {
	// Spacing is the list_spacing value: compact, tight, or space.
	Spacing string
	// DefaultFocus is where keys go first: domain.FocusSearch or FocusList.
	DefaultFocus string
	// PackageManager labels package.json scripts.
	PackageManager string
	// Command returns how a script is run, shown in the preview header.
	Command func(domain.Script) string
	// Location formats a file path for display.
	Location func(string) string
	// MaxHeight caps the inline height (default InlineMaxHeight).
	MaxHeight int
	// CopyText returns what c copies for a script (default: its name).
	CopyText func(domain.Script) string
	// Copy writes text to the clipboard; nil disables c.
	Copy func(string) error
	// CloseOnCopy quits the picker after a successful copy.
	CloseOnCopy bool
	// Open builds the command that opens a script's file at its line in
	// the editor; nil disables o.
	Open func(domain.Script) (*exec.Cmd, error)
}

// editorClosedMsg reports that the editor opened with o has exited.
type editorClosedMsg struct{ err error }

// pickerFocus is where keystrokes go.
type pickerFocus int

const (
	focusSearch pickerFocus = iota
	focusList
)

type pickerKeys struct {
	Run         key.Binding
	Copy        key.Binding
	Open        key.Binding
	ToggleFocus key.Binding
	SearchNav   key.Binding
	ListNav     key.Binding
	ListPage    key.Binding
	ToSearch    key.Binding
	ScrollDown  key.Binding
	ScrollUp    key.Binding
	HalfDown    key.Binding
	HalfUp      key.Binding
	Help        key.Binding
	Quit        key.Binding
	ForceQuit   key.Binding
	searchUp    key.Binding
	searchDown  key.Binding
	previewDown key.Binding
	previewUp   key.Binding
}

func newPickerKeys() pickerKeys {
	return pickerKeys{
		Run:         key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "run")),
		Copy:        key.NewBinding(key.WithKeys("c", "y"), key.WithHelp("c/y", "copy")),
		Open:        key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "open file")),
		ToggleFocus: key.NewBinding(key.WithKeys("esc", "tab"), key.WithHelp("esc/tab", "switch focus")),
		SearchNav:   key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", "move")),
		ListNav:     key.NewBinding(key.WithKeys("up", "down", "k", "j"), key.WithHelp("↑/↓/j/k", "move")),
		ListPage:    key.NewBinding(key.WithKeys("left", "right", "h", "l"), key.WithHelp("←/→/h/l", "page")),
		ToSearch:    key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		ScrollDown:  key.NewBinding(key.WithKeys("J"), key.WithHelp("J/K", "scroll preview")),
		ScrollUp:    key.NewBinding(key.WithKeys("K"), key.WithHelp("K", "scroll preview up")),
		HalfDown:    key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d/u", "preview ½ page")),
		HalfUp:      key.NewBinding(key.WithKeys("ctrl+u"), key.WithHelp("ctrl+u", "preview ½ page up")),
		Help:        key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "more")),
		Quit:        key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		ForceQuit:   key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
		searchUp:    key.NewBinding(key.WithKeys("up", "ctrl+p")),
		searchDown:  key.NewBinding(key.WithKeys("down", "ctrl+n")),
		previewDown: key.NewBinding(key.WithKeys("shift+down"), key.WithHelp("shift+↑/↓", "scroll preview")),
		previewUp:   key.NewBinding(key.WithKeys("shift+up")),
	}
}

// listKeyMap restricts the list to navigation: hjkl and arrows, plus
// home/end. Filtering, help, and quitting are handled by the picker.
func listKeyMap() list.KeyMap {
	km := list.DefaultKeyMap()
	km.CursorUp = key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up"))
	km.CursorDown = key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down"))
	km.PrevPage = key.NewBinding(key.WithKeys("left", "h", "pgup"), key.WithHelp("←/h", "prev page"))
	km.NextPage = key.NewBinding(key.WithKeys("right", "l", "pgdown"), key.WithHelp("→/l", "next page"))
	km.GoToStart = key.NewBinding(key.WithKeys("g", "home"), key.WithHelp("g", "first"))
	km.GoToEnd = key.NewBinding(key.WithKeys("G", "end"), key.WithHelp("G", "last"))
	for _, b := range []*key.Binding{&km.Filter, &km.ClearFilter, &km.CancelWhileFiltering, &km.AcceptWhileFiltering, &km.ShowFullHelp, &km.CloseFullHelp, &km.Quit, &km.ForceQuit} {
		b.SetEnabled(false)
	}
	return km
}

// ScriptPicker is an inline split view: a fuzzy search and script list on
// the left, what the selected script does on the right. Enter picks the
// selected script (the best match while searching) and quits.
type ScriptPicker struct {
	search      textinput.Model
	list        list.Model
	preview     ScriptPreview
	help        help.Model
	keys        pickerKeys
	styles      PickerStyles
	responsive  *ResponsiveManager
	layout      SplitLayout
	focus       pickerFocus
	maxHeight   int
	width       int
	height      int
	chosen      *domain.Script
	done        bool
	copyText    func(domain.Script) string
	copy        func(string) error
	closeOnCopy bool
	open        func(domain.Script) (*exec.Cmd, error)
	// copied is the text copied when the picker closed on copy.
	copied string
	// notice is a one-off message shown in the status line (copy result).
	notice string
}

// NewScriptPicker creates a picker over scripts.
func NewScriptPicker(scripts []domain.Script, theme Theme, opts ScriptPickerOptions) ScriptPicker {
	styles := NewPickerStyles(theme)
	if opts.Command == nil {
		opts.Command = func(s domain.Script) string { return s.Name }
	}
	if opts.Location == nil {
		opts.Location = func(p string) string { return p }
	}
	m := ScriptPicker{
		preview:     NewScriptPreview(styles, opts.Command, opts.Location),
		help:        help.New(),
		keys:        newPickerKeys(),
		styles:      styles,
		responsive:  NewResponsiveManager(DefaultWidth),
		layout:      NewSplitLayout(styles.Pane),
		maxHeight:   opts.MaxHeight,
		copyText:    opts.CopyText,
		copy:        opts.Copy,
		closeOnCopy: opts.CloseOnCopy,
		open:        opts.Open,
	}
	if m.copyText == nil {
		m.copyText = func(s domain.Script) string { return s.Name }
	}
	m.keys.Copy.SetEnabled(m.copy != nil)
	m.keys.Open.SetEnabled(m.open != nil)
	if m.maxHeight <= 0 {
		m.maxHeight = InlineMaxHeight
	}

	m.search = textinput.New()
	m.search.Prompt = GlyphPrompt
	m.search.Placeholder = SearchPlaceholder
	m.search.TextStyle = styles.Text
	m.search.PlaceholderStyle = styles.Muted
	m.search.Cursor.Style = styles.PromptActive

	// The search input above replaces the list's title, filter, and status
	// bar; the list only shows matching items.
	m.list = NewListModel(NewScriptItems(scripts, opts.PackageManager), newScriptDelegate(styles, opts.Spacing), DefaultWidth, DefaultHeight, theme)
	m.list.KeyMap = listKeyMap()
	m.list.SetShowHelp(false)
	m.list.SetShowTitle(false)
	m.list.SetShowFilter(false)
	m.list.SetShowStatusBar(false)
	m.list.SetFilteringEnabled(true)
	m.list.Filter = list.DefaultFilter

	m.help.Styles.ShortKey = styles.HelpKey
	m.help.Styles.FullKey = styles.HelpKey
	m.help.Styles.ShortDesc = styles.HelpDesc
	m.help.Styles.FullDesc = styles.HelpDesc
	m.help.Styles.ShortSeparator = styles.HelpDesc
	m.help.Styles.FullSeparator = styles.HelpDesc
	m.help.Styles.Ellipsis = styles.HelpDesc

	if opts.DefaultFocus == domain.FocusList {
		m.setFocus(focusList)
	} else {
		m.setFocus(focusSearch)
	}
	m.resize(DefaultWidth, DefaultHeight)
	m.syncPreview()
	return m
}

// Chosen returns the script picked with enter, if any.
func (m ScriptPicker) Chosen() (domain.Script, bool) {
	if m.chosen == nil {
		return domain.Script{}, false
	}
	return *m.chosen, true
}

// Copied returns the text copied when the picker closed on copy, if any.
func (m ScriptPicker) Copied() (string, bool) {
	return m.copied, m.copied != ""
}

// Init starts the search cursor blinking.
func (m ScriptPicker) Init() tea.Cmd { return textinput.Blink }

func (m ScriptPicker) split() bool { return ShouldSplit(m.responsive.Breakpoint()) }

func (m *ScriptPicker) setFocus(f pickerFocus) {
	m.focus = f
	if f == focusSearch {
		m.search.Focus()
		m.search.PromptStyle = m.styles.PromptActive
	} else {
		m.search.Blur()
		m.search.PromptStyle = m.styles.PromptBlurred
	}
}

func (m *ScriptPicker) resize(width, height int) {
	m.width, m.height = width, height
	m.responsive.SetWidth(width)
	m.help.Width = width

	total := max(min(height-InlineReservedRows, m.maxHeight), MinBodyHeight)
	m.layout.Width = width
	m.layout.Height = max(total-lipgloss.Height(m.footer()), MinBodyHeight)

	var listWidth, h int
	if m.split() {
		var previewWidth int
		listWidth, previewWidth, h = m.layout.ContentSizes()
		m.preview.SetSize(previewWidth, h)
	} else {
		listWidth, h = m.layout.SingleContentSize()
	}
	m.list.SetSize(listWidth, max(h-PickerHeaderRows, MinContentSize))
	m.search.Width = max(listWidth-lipgloss.Width(m.search.Prompt)-MinContentSize, MinContentSize)
}

// applySearch filters the list; the best match is selected.
func (m *ScriptPicker) applySearch() {
	if q := strings.TrimSpace(m.search.Value()); q != "" {
		m.list.SetFilterText(q)
	} else {
		m.list.ResetFilter()
		m.list.Select(FirstItem)
	}
	m.syncPreview()
}

func (m *ScriptPicker) syncPreview() {
	if item, ok := m.list.SelectedItem().(ScriptItem); ok {
		m.preview.SetItem(&item)
	} else {
		m.preview.SetItem(nil)
	}
}

// Update handles keys and resizes.
func (m ScriptPicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil
	case editorClosedMsg:
		if msg.err != nil {
			m.notice = "open failed: " + msg.err.Error()
		}
		return m, nil
	case tea.KeyMsg:
		m.notice = ""
		switch {
		case key.Matches(msg, m.keys.ForceQuit):
			return m.quit()
		case key.Matches(msg, m.keys.Run):
			if item, ok := m.list.SelectedItem().(ScriptItem); ok {
				s := item.Script
				m.chosen = &s
				return m.quit()
			}
			return m, nil
		case key.Matches(msg, m.keys.ToggleFocus):
			if m.focus == focusSearch {
				m.setFocus(focusList)
				return m, nil
			}
			m.setFocus(focusSearch)
			return m, textinput.Blink
		case key.Matches(msg, m.keys.previewDown):
			m.preview.ScrollDown(ScrollStep)
			return m, nil
		case key.Matches(msg, m.keys.previewUp):
			m.preview.ScrollDown(-ScrollStep)
			return m, nil
		}
		if m.focus == focusSearch {
			return m.updateSearch(msg)
		}
		return m.updateList(msg)
	}

	var cmds []tea.Cmd
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	cmds = append(cmds, cmd)
	m.list, cmd = m.list.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

// updateSearch: typing edits the search; arrows (and ctrl+p/n) move the
// selection.
func (m ScriptPicker) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.searchUp):
		m.list.CursorUp()
		m.syncPreview()
		return m, nil
	case key.Matches(msg, m.keys.searchDown):
		m.list.CursorDown()
		m.syncPreview()
		return m, nil
	}
	before := m.search.Value()
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	if m.search.Value() != before {
		m.applySearch()
	}
	return m, cmd
}

// updateList: hjkl/arrows navigate, J/K and ctrl+d/u scroll the preview.
func (m ScriptPicker) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m.quit()
	case key.Matches(msg, m.keys.Copy):
		return m.copySelected()
	case key.Matches(msg, m.keys.Open):
		return m.openSelected()
	case key.Matches(msg, m.keys.ToSearch):
		m.setFocus(focusSearch)
		return m, textinput.Blink
	case key.Matches(msg, m.keys.Help):
		m.help.ShowAll = !m.help.ShowAll
		m.resize(m.width, m.height)
		return m, nil
	case key.Matches(msg, m.keys.ScrollDown):
		m.preview.ScrollDown(ScrollStep)
		return m, nil
	case key.Matches(msg, m.keys.ScrollUp):
		m.preview.ScrollDown(-ScrollStep)
		return m, nil
	case key.Matches(msg, m.keys.HalfDown):
		m.preview.ScrollDown(m.preview.HalfPage())
		return m, nil
	case key.Matches(msg, m.keys.HalfUp):
		m.preview.ScrollDown(-m.preview.HalfPage())
		return m, nil
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	m.syncPreview()
	return m, cmd
}

// copySelected copies the selected script and, with CloseOnCopy, quits.
func (m ScriptPicker) copySelected() (tea.Model, tea.Cmd) {
	item, ok := m.list.SelectedItem().(ScriptItem)
	if !ok {
		return m, nil
	}
	text := m.copyText(item.Script)
	if err := m.copy(text); err != nil {
		m.notice = "copy failed: " + err.Error()
		return m, nil
	}
	if m.closeOnCopy {
		m.copied = text
		return m.quit()
	}
	m.notice = "copied " + text
	return m, nil
}

// openSelected suspends the picker and opens the selected script's file at
// its line in the editor; the picker resumes when the editor exits.
func (m ScriptPicker) openSelected() (tea.Model, tea.Cmd) {
	item, ok := m.list.SelectedItem().(ScriptItem)
	if !ok {
		return m, nil
	}
	cmd, err := m.open(item.Script)
	if err != nil {
		m.notice = "open failed: " + err.Error()
		return m, nil
	}
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg { return editorClosedMsg{err: err} })
}

func (m ScriptPicker) quit() (tea.Model, tea.Cmd) {
	m.done = true
	return m, tea.Quit
}

func (m ScriptPicker) shortHelpKeys() []key.Binding {
	var all []key.Binding
	if m.focus == focusSearch {
		all = []key.Binding{m.keys.Run, m.keys.SearchNav, m.keys.ToggleFocus, m.keys.ForceQuit}
	} else {
		all = []key.Binding{m.keys.Run, m.keys.Copy, m.keys.Open, m.keys.ListNav, m.keys.ToggleFocus, m.keys.Quit, m.keys.Help}
	}
	var keep int
	switch m.responsive.Breakpoint() {
	case BreakpointXS:
		keep = 2
	case BreakpointSM:
		keep = 3
	default:
		keep = len(all)
	}
	return all[:min(keep, len(all))]
}

func (m ScriptPicker) fullHelpKeys() [][]key.Binding {
	return [][]key.Binding{
		{m.keys.Run, m.keys.Copy, m.keys.Open, m.keys.ToggleFocus, m.keys.ToSearch, m.keys.Quit},
		{m.keys.ListNav, m.keys.ListPage, m.keys.SearchNav},
		{m.keys.ScrollDown, m.keys.HalfDown, m.keys.previewDown},
	}
}

func (m ScriptPicker) footer() string {
	var view string
	if m.help.ShowAll {
		view = m.help.FullHelpView(m.fullHelpKeys())
	} else {
		view = m.help.ShortHelpView(m.shortHelpKeys())
	}
	return m.styles.Help.Render(view)
}

// statusLine shows the match count right-aligned under the search, and the
// last copy result on the left.
func (m ScriptPicker) statusLine(width int) string {
	count := m.styles.Status.Render(fmt.Sprintf("%d/%d", len(m.list.VisibleItems()), len(m.list.Items())))
	right := lipgloss.PlaceHorizontal(width, lipgloss.Right, count)
	if m.notice == "" {
		return right
	}
	room := width - lipgloss.Width(count) - 1
	if room <= 0 {
		return right
	}
	notice := m.styles.Status.Render(ansi.Truncate(m.notice, room, GlyphEllipsis))
	return notice + lipgloss.PlaceHorizontal(width-lipgloss.Width(notice), lipgloss.Right, count)
}

func (m ScriptPicker) listPane() string {
	return m.search.View() + "\n" + m.statusLine(m.list.Width()) + "\n" + m.list.View()
}

// View renders the panes and key help; it is empty once the picker is done
// so the inline UI is cleared before the script runs.
func (m ScriptPicker) View() string {
	if m.done {
		return ""
	}
	var body string
	if m.split() {
		body = m.layout.Render(m.listPane(), m.preview.View())
	} else {
		body = m.layout.RenderSingle(m.listPane())
	}
	return body + "\n" + m.footer()
}
