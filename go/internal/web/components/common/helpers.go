package common

import (
	"context"
	"fmt"
	"rif/internal/consts/keys"
	"rif/internal/models"
	"strings"
	"unicode/utf8"
)

func Nl2Br(text string) string {
	return strings.ReplaceAll(text, "\n", "<br>")
}

// TruncateLines keeps only first n lines
func TruncateLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return s
	}
	return strings.Join(lines[:n], "\n") + "..."
}

// FormatDropCap wraps the first letter in a span and handles newlines
func FormatDropCap(s string) string {
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	first := string(r)
	rest := s[size:]

	// Apply Nl2Br to the rest of the text
	rest = Nl2Br(rest)

	return fmt.Sprintf(`<span class="letter">%s</span>%s`, first, rest)
}

// Letter returns just the first letter (Old behavior, maybe used for sorting?)
func Letter(s string) string {
	if s == "" {
		return ""
	}
	r, _ := utf8.DecodeRuneInString(s)
	return string(r)
}

// BoolToInt converts bool to int (0 or 1)
func BoolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// GetUser extracts user from context (for use in templates)
func GetUser(ctx context.Context) *models.User {
	if val := ctx.Value(keys.User); val != nil {
		if u, ok := val.(*models.User); ok {
			return u
		}
	}
	return nil
}
