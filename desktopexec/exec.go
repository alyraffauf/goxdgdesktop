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
	for i := 0; i+1 < len(cmdline); i++ {
		if cmdline[i] != '%' {
			continue
		}
		switch cmdline[i+1] {
		case 'u', 'U', 'f', 'F':
			return true
		case '%', 'i', 'c', 'k':
			i++
		}
	}
	return false
}

func QuoteShellArg(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

// expandFieldCodes expands desktop Exec field codes in a single pass over the
// template so percent sequences inside the inserted URL are never re-expanded.
func expandFieldCodes(cmdline, quotedURL string) (string, bool) {
	var out strings.Builder
	out.Grow(len(cmdline) + len(quotedURL))
	substituted := false

	for i := 0; i < len(cmdline); i++ {
		if cmdline[i] != '%' || i+1 >= len(cmdline) {
			out.WriteByte(cmdline[i])
			continue
		}
		switch cmdline[i+1] {
		case '%':
			out.WriteByte('%')
			i++
		case 'u', 'U', 'f', 'F':
			out.WriteString(quotedURL)
			substituted = true
			i++
		case 'i', 'c', 'k':
			i++
		default:
			out.WriteByte('%')
		}
	}

	return out.String(), substituted
}

func SubstituteURL(cmdline, rawURL string) string {
	expanded, _ := expandFieldCodes(cmdline, QuoteShellArg(rawURL))
	return expanded
}

func SubstituteOrAppendURL(cmdline, rawURL string) string {
	quotedURL := QuoteShellArg(rawURL)
	expanded, substituted := expandFieldCodes(cmdline, quotedURL)
	if !substituted && rawURL != "" {
		expanded += " " + quotedURL
	}
	return expanded
}
