package templates

import (
	"fmt"
	"html/template"
	"strings"
)

// GetBaseFuncMap returns common template functions
func GetBaseFuncMap() template.FuncMap {
	return template.FuncMap{
		"nl2br":  nl2br,
		"sub":    sub,
		"add":    add,
		"seq":    seq,
		"mod":    mod,
		"letter": letter,
	}
}

func nl2br(text string) template.HTML {
	return template.HTML(strings.Replace(template.HTMLEscapeString(text), "\n", "<br>", -1))
}

func sub(a, b int) int {
	return a - b
}

func add(a, b int) int {
	return a + b
}

func seq(start, end int) []int {
	var seq []int
	for i := start; i <= end; i++ {
		seq = append(seq, i)
	}
	return seq
}

func mod(a, b int) int {
	return a % b
}

func letter(s string) template.HTML {
	runes := []rune(s)
	if len(runes) == 0 {
		return ""
	}
	first := string(runes[0])
	rest := string(runes[1:])

	// Escape rest to be safe, but first is wrapped in span
	// We assume s is plain text. If it contains HTML, this might break it.
	// But heads usually are plain text.

	// Also apply nl2br to rest if needed?
	// The user wants nl2br AND letter.
	// Let's just wrap first letter.

	return template.HTML(fmt.Sprintf(`<span class="letter">%s</span>%s`,
		template.HTMLEscapeString(first),
		strings.Replace(template.HTMLEscapeString(rest), "\n", "<br>", -1)))
}
