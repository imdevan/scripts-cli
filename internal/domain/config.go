package domain

import (
	"os"
	"path/filepath"
)

// Config describes the resolved configuration.
type Config struct {
	Editor               string `toml:"editor"`
	Primary              string `toml:"primary"`
	Secondary            string `toml:"secondary"`
	Headings             string `toml:"headings"`
	Text                 string `toml:"text"`
	TextHighlight        string `toml:"text_highlight"`
	DescriptionHighlight string `toml:"description_highlight"`
	Tags                 string `toml:"tags"`
	Flags                string `toml:"flags"`
	Muted                string `toml:"muted"`
	Accent               string `toml:"accent"`
	Border               string `toml:"border"`
	Match                string `toml:"match"`
	InteractiveDefault   bool   `toml:"interactive_default"`
	ListSpacing          string `toml:"list_spacing"`
	// DefaultFocus is where keystrokes go when the picker opens: "search"
	// or "list".
	DefaultFocus string `toml:"default_focus"`
	// JSPackageManager runs package.json scripts (`<manager> run <name>`).
	JSPackageManager string `toml:"js_package_manager"`
	// CopyWithPackageManager copies the full command (`bun run <name>`,
	// `just <name>`) instead of only the script name.
	CopyWithPackageManager bool `toml:"copy_with_package_manager"`
	// CloseOnCopy quits the picker after copying a script.
	CloseOnCopy bool `toml:"close_on_copy"`
}

// Focus targets for DefaultFocus.
const (
	FocusSearch = "search"
	FocusList   = "list"
)

// DefaultJSPackageManager is the package manager used when none is set.
const DefaultJSPackageManager = "bun"

// DefaultConfig returns the default configuration values.
func DefaultConfig() Config {
	return Config{
		Editor:                 "nvim",
		Headings:               "15",
		Primary:                "02",
		Secondary:              "06",
		Text:                   "07",
		TextHighlight:          "06",
		DescriptionHighlight:   "05",
		Tags:                   "13",
		Flags:                  "12",
		Muted:                  "08",
		Accent:                 "13",
		Border:                 "08",
		Match:                  "03",
		InteractiveDefault:     true,
		ListSpacing:            "compact",
		DefaultFocus:           FocusSearch,
		JSPackageManager:       DefaultJSPackageManager,
		CopyWithPackageManager: true,
		CloseOnCopy:            true,
	}
}

func xdgHome(envKey, fallbackSuffix string) string {
	if value := os.Getenv(envKey); value != "" {
		return value
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, fallbackSuffix)
}
