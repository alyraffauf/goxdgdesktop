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

func TestSubstituteURLDoesNotReexpandFieldCodesInURL(t *testing.T) {
	cases := []struct {
		rawURL string
		want   string
	}{
		{
			rawURL: "https://example.com/%F0;touch$IFS/tmp/INJECTED;",
			want:   "firefox 'https://example.com/%F0;touch$IFS/tmp/INJECTED;'",
		},
		{
			rawURL: "https://example.com/a'b?c=%u&d=%U&e=%f&g=%F&h=%i%c%k&p=%%",
			want:   "firefox 'https://example.com/a'\"'\"'b?c=%u&d=%U&e=%f&g=%F&h=%i%c%k&p=%%'",
		},
	}

	for _, field := range []string{"%u", "%U", "%f", "%F"} {
		for _, tc := range cases {
			got := SubstituteOrAppendURL("firefox "+field, tc.rawURL)
			if got != tc.want {
				t.Fatalf("field %s url %q: got %q, want %q", field, tc.rawURL, got, tc.want)
			}
			tokens, err := Split(got)
			if err != nil {
				t.Fatalf("Split(%q) error = %v", got, err)
			}
			wantTokens := []string{"firefox", tc.rawURL}
			if !reflect.DeepEqual(tokens, wantTokens) {
				t.Fatalf("field %s url %q: Split(%q) = %#v, want %#v", field, tc.rawURL, got, tokens, wantTokens)
			}
		}
	}
}

func TestEscapedPercentIsLiteralAndMetadataCodesAreStripped(t *testing.T) {
	if HasURLOrFileFieldCode("browser --profile=%%u") {
		t.Fatalf("HasURLOrFileFieldCode treated escaped %%%%u as a field code")
	}
	if !HasURLOrFileFieldCode("browser %%%u") {
		t.Fatalf("HasURLOrFileFieldCode missed field code after escaped percent")
	}

	got := SubstituteOrAppendURL("browser --profile=%%u", "https://example.com")
	want := "browser --profile=%u 'https://example.com'"
	if got != want {
		t.Fatalf("SubstituteOrAppendURL escaped percent = %q, want %q", got, want)
	}

	got = SubstituteURL("firefox %u %i %c %k 100%%", "https://example.com/%i")
	want = "firefox 'https://example.com/%i'    100%"
	if got != want {
		t.Fatalf("SubstituteURL metadata and percent = %q, want %q", got, want)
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
