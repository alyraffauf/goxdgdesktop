package xdg

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindDesktopFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data-home"))
	t.Setenv("XDG_DATA_DIRS", filepath.Join(dir, "data-dir"))
	t.Setenv("HOME", filepath.Join(dir, "home"))

	apps := filepath.Join(dir, "data-dir", "applications")
	if err := os.MkdirAll(apps, 0o755); err != nil {
		t.Fatal(err)
	}
	desktop := filepath.Join(apps, "example.desktop")
	if err := os.WriteFile(desktop, []byte("[Desktop Entry]\nName=Example\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := FindDesktopFile("example.desktop"); got != desktop {
		t.Fatalf("FindDesktopFile = %q, want %q", got, desktop)
	}
}
