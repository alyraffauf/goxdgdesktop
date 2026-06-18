package desktopexec

import (
	"strings"

	"github.com/kballard/go-shellquote"
)

func Split(cmd string) ([]string, error) {
	return shellquote.Split(cmd)
}

func Join(tokens ...string) string {
	return shellquote.Join(tokens...)
}

func IsEnvAssignment(token string) bool {
	return strings.Contains(token, "=") && !strings.HasPrefix(token, "/") && !strings.HasPrefix(token, "-")
}

func ExecutablePath(cmd string) string {
	tokens, err := shellquote.Split(cmd)
	if err != nil {
		return ""
	}
	idx := 0
	if idx < len(tokens) && tokens[idx] == "env" {
		idx++
	}
	for idx < len(tokens) && IsEnvAssignment(tokens[idx]) {
		idx++
	}
	if idx < len(tokens) {
		return tokens[idx]
	}
	return ""
}

func IsMetadataFieldCode(token string) bool {
	return token == "%i" || token == "%c" || token == "%k"
}

func HasURLOrFileFieldCode(cmdline string) bool {
	return strings.Contains(cmdline, "%u") ||
		strings.Contains(cmdline, "%U") ||
		strings.Contains(cmdline, "%f") ||
		strings.Contains(cmdline, "%F")
}

func QuoteShellArg(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

func SubstituteURL(cmdline, rawURL string) string {
	quotedURL := QuoteShellArg(rawURL)

	cmdline = strings.ReplaceAll(cmdline, "%u", quotedURL)
	cmdline = strings.ReplaceAll(cmdline, "%U", quotedURL)
	cmdline = strings.ReplaceAll(cmdline, "%f", quotedURL)
	cmdline = strings.ReplaceAll(cmdline, "%F", quotedURL)

	for _, code := range []string{"%i", "%c", "%k"} {
		cmdline = strings.ReplaceAll(cmdline, code, "")
	}

	return cmdline
}

func SubstituteOrAppendURL(cmdline, rawURL string) string {
	hasFieldCode := HasURLOrFileFieldCode(cmdline)
	cmdline = SubstituteURL(cmdline, rawURL)
	if !hasFieldCode && rawURL != "" {
		cmdline += " " + QuoteShellArg(rawURL)
	}
	return cmdline
}
