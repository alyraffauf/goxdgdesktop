package xdg

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func DataHome() string {
	if dataHome := os.Getenv("XDG_DATA_HOME"); dataHome != "" {
		return dataHome
	}
	if home := os.Getenv("HOME"); home != "" {
		return filepath.Join(home, ".local", "share")
	}
	return ""
}

func DataDirs() []string {
	var dirs []string
	if dataHome := DataHome(); dataHome != "" {
		dirs = append(dirs, dataHome)
	}

	dataDirsEnv := os.Getenv("XDG_DATA_DIRS")
	if dataDirsEnv == "" {
		dataDirsEnv = "/usr/local/share:/usr/share"
	}
	for _, dir := range strings.Split(dataDirsEnv, ":") {
		if dir != "" {
			dirs = append(dirs, dir)
		}
	}

	dirs = append(dirs, "/var/lib/flatpak/exports/share")
	if home := os.Getenv("HOME"); home != "" {
		dirs = append(dirs, filepath.Join(home, ".local", "share", "flatpak", "exports", "share"))
	}

	return dedupe(dirs)
}

func ApplicationsDirs() []string {
	dataDirs := DataDirs()
	out := make([]string, 0, len(dataDirs))
	for _, dir := range dataDirs {
		out = append(out, filepath.Join(dir, "applications"))
	}
	return out
}

func FindDesktopFile(appID string) string {
	for _, dir := range ApplicationsDirs() {
		path := filepath.Join(dir, appID)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

func HostCommand(name string, args ...string) *exec.Cmd {
	if os.Getenv("FLATPAK_ID") != "" {
		hostArgs := append([]string{"--host", name}, args...)
		return exec.Command("flatpak-spawn", hostArgs...)
	}
	return exec.Command(name, args...)
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, item := range in {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}
