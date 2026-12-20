package scripts

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"

	"github.com/scripts-cli/internal/domain"
)

// ExitError carries a script's non-zero exit code.
type ExitError struct {
	Code int
}

func (e *ExitError) Error() string { return fmt.Sprintf("script exited with code %d", e.Code) }

// Run runs a script in the foreground with the terminal attached. Interrupts
// are left to the script; a non-zero exit is returned as *ExitError.
func Run(s domain.Script, packageManager string) error {
	args := RunArgs(s, packageManager)
	bin, err := exec.LookPath(args[0])
	if err != nil {
		return fmt.Errorf("%s not found: %w", args[0], err)
	}
	cmd := exec.Command(bin, args[1:]...)
	cmd.Dir = s.Dir
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	// The script gets ctrl+c from the terminal; don't exit before it does.
	signal.Ignore(os.Interrupt)
	defer signal.Reset(os.Interrupt)

	err = cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return &ExitError{Code: exitErr.ExitCode()}
	}
	return err
}

// RunArgs returns the command line that runs a script: the package
// manager for package.json scripts, or the script's task runner.
func RunArgs(s domain.Script, packageManager string) []string {
	switch s.Source {
	case domain.SourceJust:
		return []string{"just", "--justfile", s.File, "--working-directory", s.Dir, s.Name}
	case domain.SourceMake:
		return []string{"make", "--no-print-directory", "-C", s.Dir, "-f", s.File, s.Name}
	case domain.SourceTask:
		return []string{"task", "--taskfile", s.File, s.Name}
	case domain.SourceMoon:
		return []string{"moon", "run", moonTarget(s)}
	case domain.SourceMise:
		return []string{"mise", "run", s.Name}
	default:
		if strings.TrimSpace(packageManager) == "" {
			packageManager = domain.DefaultJSPackageManager
		}
		return []string{packageManager, "run", s.Name}
	}
}

// DisplayCommand is the short form of RunArgs shown to the user.
func DisplayCommand(s domain.Script, packageManager string) string {
	switch s.Source {
	case domain.SourceJust, domain.SourceMake, domain.SourceTask:
		return string(s.Source) + " " + s.Name
	}
	return strings.Join(RunArgs(s, packageManager), " ")
}

// moonTarget is a moon task's target: project:task.
func moonTarget(s domain.Script) string {
	if s.Project == "" {
		return s.Name
	}
	return s.Project + ":" + s.Name
}
