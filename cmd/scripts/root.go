package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/scripts-cli/internal/adapters/clipboard"
	"github.com/scripts-cli/internal/adapters/editor"
	"github.com/scripts-cli/internal/adapters/tty"
	"github.com/scripts-cli/internal/config"
	"github.com/scripts-cli/internal/domain"
	pkg "github.com/scripts-cli/internal/package"
	"github.com/scripts-cli/internal/scripts"
	"github.com/scripts-cli/internal/ui"
	"github.com/scripts-cli/internal/utils"
)

// Metadata loaded from package.toml at build time
var (
	version = pkg.Version()
	name    = pkg.Name()
	short   = pkg.Short()
)

type rootOptions struct {
	configPath  string
	showVersion bool
	list        bool
}

var rootCmd = newRootCmd()

// Execute is the CLI entrypoint.
func Execute() error {
	return rootCmd.Execute()
}

func newRootCmd() *cobra.Command {
	opts := &rootOptions{}
	cmd := &cobra.Command{
		Use:           name,
		Short:         short,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.showVersion {
				cmd.Printf("%s\n", resolvedVersion())
				return nil
			}
			return runPicker(opts)
		},
	}

	// @docs-flag-group
	//
	// 	name: Config
	// 	description:
	//
	// 		Define a config.toml file to use instead of the global one.
	//	flags: config
	cmd.Flags().StringVarP(&opts.configPath, "config", "c", "", "config file path")

	// @docs-flag-group
	//
	// 	name: Meta
	//	flags: version
	cmd.Flags().BoolVarP(&opts.showVersion, "version", "v", false, "print version information")

	// @docs-flag-group
	//
	// 	name: Output
	// 	description:
	//
	// 		Print the scripts as a plain list instead of opening the picker.
	// 		Also the default when interactive_default = false.
	//	flags: list
	cmd.Flags().BoolVarP(&opts.list, "list", "l", false, "print the scripts as a list instead of opening the picker")

	cmd.AddCommand(newConfigCmd())
	cmd.AddCommand(newCompletionCmd())

	return cmd
}

func resolvedVersion() string {
	ver := version
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ver
	}
	if ver == "dev" && strings.TrimSpace(info.Main.Version) != "" && info.Main.Version != "(devel)" {
		ver = info.Main.Version
	}
	return ver
}

func loadConfig(cwd, override string) domain.Config {
	manager := config.NewManager(cwd)
	var cfg domain.Config
	var err error
	if override != "" {
		cfg, err = manager.LoadWithOverride(override)
	} else {
		cfg, err = manager.Load()
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: %v (using defaults)\n", err)
		return domain.DefaultConfig()
	}
	return cfg
}

// runPicker lists the scripts of the current package, lets the user pick
// one, and runs it.
func runPicker(opts *rootOptions) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}
	cfg := loadConfig(cwd, opts.configPath)

	found, err := scripts.Discover(cwd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: %v\n", err)
	}
	if len(found) == 0 {
		return errors.New("no scripts found: no package.json, justfile, Makefile, Taskfile, moon.yml, or mise config in this directory or its parents")
	}

	theme := ui.ThemeFromConfig(cfg)
	if opts.list || !cfg.InteractiveDefault {
		width, _, _ := term.GetSize(int(os.Stdout.Fd()))
		fmt.Fprint(os.Stdout, ui.RenderScriptList(found, ui.NewPickerStyles(theme), cfg.JSPackageManager, width))
		return nil
	}

	picker := ui.NewScriptPicker(found, theme, ui.ScriptPickerOptions{
		Spacing:        cfg.ListSpacing,
		DefaultFocus:   cfg.DefaultFocus,
		PackageManager: cfg.JSPackageManager,
		Command: func(s domain.Script) string {
			return scripts.DisplayCommand(s, cfg.JSPackageManager)
		},
		Location: func(path string) string { return utils.DisplayPath(cwd, path) },
		CopyText: func(s domain.Script) string {
			if cfg.CopyWithPackageManager {
				return scripts.DisplayCommand(s, cfg.JSPackageManager)
			}
			return s.Name
		},
		Copy:        clipboard.Adapter{}.WriteText,
		CloseOnCopy: cfg.CloseOnCopy,
		Open: func(s domain.Script) (*exec.Cmd, error) {
			return editor.New(cfg.Editor).CommandAtLine(s.File, s.Line)
		},
	})

	final, err := tea.NewProgram(picker, tty.GetProgramOptions(tea.WithoutSignalHandler())...).Run()
	if err != nil {
		return fmt.Errorf("failed to run script picker: %w", err)
	}
	result := final.(ui.ScriptPicker)
	styles := ui.NewPickerStyles(theme)
	if copied, ok := result.Copied(); ok {
		fmt.Fprintln(os.Stderr, styles.Muted.Render("copied "+copied))
		return nil
	}
	chosen, ok := result.Chosen()
	if !ok {
		return nil
	}

	fmt.Fprintln(os.Stderr, styles.Muted.Render(ui.GlyphPrompt+scripts.DisplayCommand(chosen, cfg.JSPackageManager)))
	return scripts.Run(chosen, cfg.JSPackageManager)
}
