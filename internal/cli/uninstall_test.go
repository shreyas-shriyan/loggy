package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shreyas-shriyan/loggy/internal/tui"
)

func TestUninstallCancel(t *testing.T) {
	t.Setenv("LOGGY_CONFIG", "")
	tmp := t.TempDir()
	exe := filepath.Join(tmp, "loggy")
	if err := os.WriteFile(exe, []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	r := uninstallRunner{
		exePath:     func() (string, error) { return exe, nil },
		defaultPath: func() (string, error) { return filepath.Join(tmp, "loggy", "config.yaml"), nil },
		confirm:     func(string, bool) (bool, error) { return false, nil },
		removeExe:   removeExecutable,
	}
	if err := r.run(&out, "", false, false); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "cancelled") {
		t.Fatalf("expected cancellation message, got %q", out.String())
	}
	if _, err := os.Stat(exe); err != nil {
		t.Fatalf("expected binary to remain: %v", err)
	}
}

func TestUninstallCtrlCCancel(t *testing.T) {
	tmp := t.TempDir()
	exe := filepath.Join(tmp, "loggy")
	if err := os.WriteFile(exe, []byte("bin"), 0o755); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	r := uninstallRunner{
		exePath:   func() (string, error) { return exe, nil },
		confirm:   func(string, bool) (bool, error) { return false, tui.ErrBack },
		removeExe: removeExecutable,
	}
	if err := quietBack(r.run(&out, "", false, false)); err != nil {
		t.Fatalf("expected quietBack(ErrBack) == nil, got %v", err)
	}
	if _, err := os.Stat(exe); err != nil {
		t.Fatalf("expected binary to remain: %v", err)
	}
}

func TestUninstallYesPreservesConfigByDefault(t *testing.T) {
	t.Setenv("LOGGY_CONFIG", "")
	tmp := t.TempDir()
	exe := filepath.Join(tmp, "bin", "loggy")
	cfg := filepath.Join(tmp, "cfg", "loggy", "config.yaml")
	for _, p := range []string{exe, cfg} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer
	r := uninstallRunner{
		exePath:     func() (string, error) { return exe, nil },
		defaultPath: func() (string, error) { return cfg, nil },
		confirm:     func(string, bool) (bool, error) { t.Fatal("unexpected prompt"); return false, nil },
		removeExe:   removeExecutable,
	}
	if err := r.run(&out, cfg, true, false); err != nil {
		t.Fatalf("run: %v", err)
	}
	if _, err := os.Stat(exe); !os.IsNotExist(err) {
		t.Fatalf("expected binary removed, stat err = %v", err)
	}
	if _, err := os.Stat(cfg); err != nil {
		t.Fatalf("expected config preserved: %v", err)
	}
}

func TestUninstallPurgeDefaultConfigDir(t *testing.T) {
	t.Setenv("LOGGY_CONFIG", "")
	tmp := t.TempDir()
	exe := filepath.Join(tmp, "bin", "loggy")
	cfgDir := filepath.Join(tmp, "cfg", "loggy")
	cfg := filepath.Join(cfgDir, "config.yaml")
	for _, p := range []string{exe, cfg} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer
	r := uninstallRunner{
		exePath:     func() (string, error) { return exe, nil },
		defaultPath: func() (string, error) { return cfg, nil },
		confirm:     func(string, bool) (bool, error) { t.Fatal("unexpected prompt"); return false, nil },
		removeExe:   removeExecutable,
	}
	if err := r.run(&out, cfg, true, true); err != nil {
		t.Fatalf("run: %v", err)
	}
	if _, err := os.Stat(exe); !os.IsNotExist(err) {
		t.Fatalf("expected binary removed, stat err = %v", err)
	}
	if _, err := os.Stat(cfgDir); !os.IsNotExist(err) {
		t.Fatalf("expected default config dir removed, stat err = %v", err)
	}
}

func TestUninstallPurgeCustomConfigOnlyRemovesFile(t *testing.T) {
	tmp := t.TempDir()
	exe := filepath.Join(tmp, "bin", "loggy")
	customDir := filepath.Join(tmp, "custom")
	customCfg := filepath.Join(customDir, "my-loggy.yaml")
	sibling := filepath.Join(customDir, "keep.txt")
	for _, p := range []string{exe, customCfg, sibling} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer
	r := uninstallRunner{
		exePath:     func() (string, error) { return exe, nil },
		defaultPath: func() (string, error) { return filepath.Join(tmp, "other", "loggy", "config.yaml"), nil },
		confirm:     func(string, bool) (bool, error) { return false, nil },
		removeExe:   removeExecutable,
	}
	if err := r.run(&out, customCfg, true, true); err != nil {
		t.Fatalf("run: %v", err)
	}
	if _, err := os.Stat(customCfg); !os.IsNotExist(err) {
		t.Fatalf("expected custom config file removed, stat err = %v", err)
	}
	if _, err := os.Stat(sibling); err != nil {
		t.Fatalf("expected sibling file in custom dir preserved: %v", err)
	}
}

func TestUninstallInteractivePrompts(t *testing.T) {
	t.Setenv("LOGGY_CONFIG", "")
	tmp := t.TempDir()
	exe := filepath.Join(tmp, "loggy")
	cfg := filepath.Join(tmp, "cfg", "loggy", "config.yaml")
	for _, p := range []string{exe, cfg} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var prompts []string
	var out bytes.Buffer
	r := uninstallRunner{
		exePath:     func() (string, error) { return exe, nil },
		defaultPath: func() (string, error) { return cfg, nil },
		confirm: func(prompt string, _ bool) (bool, error) {
			prompts = append(prompts, prompt)
			return len(prompts) == 1, nil // accept binary removal, decline config removal
		},
		removeExe: removeExecutable,
	}
	if err := r.run(&out, cfg, false, false); err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(prompts) != 2 {
		t.Fatalf("expected 2 prompts, got %d: %v", len(prompts), prompts)
	}
	if _, err := os.Stat(exe); !os.IsNotExist(err) {
		t.Fatalf("expected binary removed, stat err = %v", err)
	}
	if _, err := os.Stat(cfg); err != nil {
		t.Fatalf("expected config preserved when declined: %v", err)
	}
}

func TestUninstallDeferredOutput(t *testing.T) {
	tmp := t.TempDir()
	exe := filepath.Join(tmp, "loggy.exe")

	var out bytes.Buffer
	r := uninstallRunner{
		exePath:   func() (string, error) { return exe, nil },
		confirm:   func(string, bool) (bool, error) { return true, nil },
		removeExe: func(string) (bool, error) { return true, nil },
	}
	if err := r.run(&out, "", true, false); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "Scheduled removal") {
		t.Fatalf("expected deferred message, got %q", out.String())
	}
}

func TestUninstallCommandRegistered(t *testing.T) {
	root := newRoot()
	cmd, _, err := root.Find([]string{"uninstall"})
	if err != nil {
		t.Fatalf("find uninstall: %v", err)
	}
	if cmd == nil || cmd.Name() != "uninstall" {
		t.Fatalf("unexpected command: %v", cmd)
	}
	if cmd.Flags().Lookup("yes") == nil || cmd.Flags().Lookup("purge") == nil {
		t.Fatal("expected --yes and --purge flags on uninstall command")
	}
}
