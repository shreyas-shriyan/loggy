package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/shreyas-shriyan/loggy/internal/config"
	"github.com/shreyas-shriyan/loggy/internal/tui"
	"github.com/spf13/cobra"
)

type uninstallRunner struct {
	exePath     func() (string, error)
	defaultPath func() (string, error)
	confirm     func(prompt string, def bool) (bool, error)
	removeExe   func(path string) (deferred bool, err error)
}

func newUninstallCmd(app *App) *cobra.Command {
	var yes, purge bool
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove loggy and optionally its configuration",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfgPath := ""
			if app.cfg != nil {
				cfgPath = app.cfg.Path()
			}
			r := uninstallRunner{
				exePath:     os.Executable,
				defaultPath: config.DefaultPath,
				confirm:     tui.Confirm,
				removeExe:   removeExecutable,
			}
			return quietBack(r.run(cmd.OutOrStdout(), cfgPath, yes, purge))
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip confirmation prompts")
	cmd.Flags().BoolVar(&purge, "purge", false, "also remove saved configuration")
	return cmd
}

func (r uninstallRunner) run(out io.Writer, cfgPath string, yes, purge bool) error {
	exe, err := r.exePath()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}

	cfgTarget, cfgIsDir, cfgExists := r.resolveConfigTarget(cfgPath)

	if !yes {
		prompt := fmt.Sprintf("Uninstall loggy (%s)?", exe)
		if purge && cfgExists {
			prompt = fmt.Sprintf("Uninstall loggy (%s) and remove configuration (%s)?", exe, cfgTarget)
		}
		ok, err := r.confirm(prompt, false)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Fprintln(out, "Uninstall cancelled.")
			return nil
		}
	}

	removeCfg := purge && cfgExists
	if !purge && !yes && cfgExists {
		ok, err := r.confirm(fmt.Sprintf("Also remove configuration at %s?", cfgTarget), false)
		if err != nil {
			return err
		}
		removeCfg = ok
	}

	if removeCfg {
		if err := deleteConfigTarget(cfgTarget, cfgIsDir); err != nil {
			return fmt.Errorf("remove config %s: %w", cfgTarget, err)
		}
		fmt.Fprintf(out, "Removed configuration: %s\n", cfgTarget)
	}

	deferred, err := r.removeExe(exe)
	if err != nil {
		return err
	}
	if deferred {
		fmt.Fprintf(out, "Scheduled removal of %s after exit.\n", exe)
	} else {
		fmt.Fprintf(out, "Removed %s\n", exe)
	}
	return nil
}

// resolveConfigTarget returns the config path or directory to delete when purging,
// whether it is a directory, and whether it currently exists on disk. Only the
// default "<configDir>/loggy" directory is removed as a directory; custom config
// paths remove only the file itself.
func (r uninstallRunner) resolveConfigTarget(cfgPath string) (target string, isDir bool, exists bool) {
	if cfgPath == "" {
		return "", false, false
	}
	if r.defaultPath != nil && os.Getenv("LOGGY_CONFIG") == "" {
		if def, err := r.defaultPath(); err == nil && filepath.Clean(cfgPath) == filepath.Clean(def) {
			dir := filepath.Dir(cfgPath)
			if filepath.Base(dir) == "loggy" {
				if _, err := os.Stat(dir); err == nil {
					return dir, true, true
				}
			}
		}
	}
	if _, err := os.Stat(cfgPath); err == nil {
		return cfgPath, false, true
	}
	return cfgPath, false, false
}

func deleteConfigTarget(target string, isDir bool) error {
	var err error
	if isDir {
		err = os.RemoveAll(target)
	} else {
		err = os.Remove(target)
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
