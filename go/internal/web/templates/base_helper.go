package templates

import (
	"html/template"
	"strings"
)

// GetBaseFuncMap returns common template functions
func GetBaseFuncMap() template.FuncMap {
	return template.FuncMap{
		"nl2br": nl2br,
		"sub":   sub,
		"add":   add,
		"seq":   seq,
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
