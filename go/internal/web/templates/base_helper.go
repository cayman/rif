package templates

import (
	"fmt"
	"html/template"
	"strings"
)

// GetBaseFuncMap returns common template functions
func GetBaseFuncMap() template.FuncMap {
	return template.FuncMap{
		"nl2br":         nl2br,
		"sub":           sub,
		"add":           add,
		"seq":           seq,
		"mod":           mod,
		"letter":        letter,
		"cleanTitle":    cleanTitle,
		"truncateLines": truncateLines,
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

	return template.HTML(fmt.Sprintf(`<span class="letter">%s</span>%s`,
		template.HTMLEscapeString(first),
		strings.Replace(template.HTMLEscapeString(rest), "\n", "<br>", -1)))
}

func cleanTitle(s string) string {
	// Replace newlines with spaces
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", "")

	// Truncate if too long
	runes := []rune(s)
	if len(runes) > 40 {
		return string(runes[:40]) + "..."
	}
	return s
}

// truncateLines truncates string to n lines.
// Note: In template pipeline {{.Text | truncateLines 4}}, the arguments are passed as truncateLines(4, .Text)
func truncateLines(linesCount int, s string) string {
	lines := strings.Split(s, "\n")
	if len(lines) > linesCount {
		return strings.Join(lines[:linesCount], "\n") + "..."
	}
	return s
}
