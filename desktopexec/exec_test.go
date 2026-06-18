package desktopexec

import (
	"reflect"
	"testing"
)

func TestExecutablePathSkipsEnv(t *testing.T) {
	if got := ExecutablePath("env FOO=bar /usr/bin/firefox %U"); got != "/usr/bin/firefox" {
		t.Fatalf("ExecutablePath = %q", got)
	}
}

func TestSubstituteOrAppendURL(t *testing.T) {
	got := SubstituteOrAppendURL("firefox --new-window %u", "https://example.com/?a=1&b=2")
	want := "firefox --new-window 'https://example.com/?a=1&b=2'"
	if got != want {
		t.Fatalf("SubstituteOrAppendURL = %q, want %q", got, want)
	}

	got = SubstituteOrAppendURL("chromium --incognito", "https://example.com")
	want = "chromium --incognito 'https://example.com'"
	if got != want {
		t.Fatalf("SubstituteOrAppendURL append = %q, want %q", got, want)
	}
}

func TestJoinSplit(t *testing.T) {
	cmd := Join("env", "FOO=bar", "/usr/bin/app", "--name", "Two Words")
	got, err := Split(cmd)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"env", "FOO=bar", "/usr/bin/app", "--name", "Two Words"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("tokens = %#v, want %#v", got, want)
	}
}
