package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadOrCreateConfig_RestrictsPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions only")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	if _, err := LoadOrCreateConfig(); err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(filepath.Join(home, ".config", "*", "config.yaml"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("config files = %v, %v", matches, err)
	}
	assertMode := func() {
		t.Helper()
		info, err := os.Stat(matches[0])
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != 0o600 {
			t.Errorf("mode = %o, want 600", got)
		}
	}
	assertMode()

	if err := os.Chmod(matches[0], 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreateConfig(); err != nil {
		t.Fatal(err)
	}
	assertMode()
}
