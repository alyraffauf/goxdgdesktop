package desktopfile

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"
)

const sampleDesktopFile = `# leading comment
[Desktop Entry]
Name=Example App
Exec=env FOO=bar upstream-app %U
Icon=example-app
Actions=new-window;new-private-window;

[Desktop Action new-window]
Name=New Window
Exec=upstream-app --new-window %U

[Desktop Action new-private-window]
Name=New Private Window
Exec=upstream-app --private-window %U
`

func TestRoundTripMatchesInput(t *testing.T) {
	dir := t.TempDir()
	output := filepath.Join(dir, "output.desktop")

	desktop := Parse([]byte(sampleDesktopFile))
	if err := desktop.Write(output); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != sampleDesktopFile {
		t.Fatalf("round trip mismatch:\n%s", got)
	}
}

func TestActions(t *testing.T) {
	got := Parse([]byte(sampleDesktopFile)).Actions()
	want := []Action{
		{ID: "new-window", Name: "New Window", Exec: "upstream-app --new-window %U"},
		{ID: "new-private-window", Name: "New Private Window", Exec: "upstream-app --private-window %U"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("actions = %#v, want %#v", got, want)
	}
}

func TestSetPreservesSectionPlacement(t *testing.T) {
	desktop := Parse([]byte(sampleDesktopFile))
	desktop.Set(EntrySection, "TryExec", "/opt/example")
	desktop.Set("Desktop Action new-window", "Exec", "/opt/example --new-window %U")

	assertValue(t, desktop, EntrySection, "TryExec", "/opt/example")
	assertValue(t, desktop, "Desktop Action new-window", "Exec", "/opt/example --new-window %U")
}

func TestFirstInFSSkipsNames(t *testing.T) {
	fsys := fstest.MapFS{
		"default.desktop": {Data: []byte("[Desktop Entry]\nName=Default\n")},
		"app.desktop":     {Data: []byte("[Desktop Entry]\nName=App\n")},
	}
	desktop, name, err := FirstInFS(fsys, "*.desktop", "default.desktop")
	if err != nil {
		t.Fatal(err)
	}
	if desktop == nil {
		t.Fatal("expected a desktop file")
	}
	if name != "app.desktop" {
		t.Fatalf("desktop name = %q, want app.desktop", name)
	}
	assertValue(t, desktop, EntrySection, "Name", "App")
}

func assertValue(t *testing.T, desktop *File, section string, key string, want string) {
	t.Helper()

	got, ok := desktop.Get(section, key)
	if !ok {
		t.Fatalf("missing %s in section %s", key, section)
	}
	if got != want {
		t.Fatalf("%s/%s = %q, want %q", section, key, got, want)
	}
}
