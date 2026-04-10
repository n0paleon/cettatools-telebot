package utils

import (
	"fmt"
	"strings"
	"time"
)

func Lines(lines ...string) string {
	return strings.Join(lines, "\n")
}

func Linef(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func EscapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

func EscapeOrDash(s string) string {
	if s == "" {
		return "-"
	}
	return EscapeHTML(s)
}

func TimeOrDash(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return EscapeHTML(t.Format("2006-01-02"))
}
