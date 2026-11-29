// Package term renders command output as a terminal-style HTML page, sized so
// a headless-browser screenshot captures all of it.
package term

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

const (
	fontPx     = 15
	lineHeight = 21
	charPx     = 9.1 // monospace advance at 15px (Menlo / DejaVu Sans Mono)
	chromePx   = 44  // title bar
	padPx      = 18
)

// Page is a rendered terminal window.
type Page struct {
	HTML          string
	Width, Height int
}

// Render draws title (window title), command (shown after a $ prompt) and the
// output lines. Lines are coloured by simple rules: test pass/fail markers,
// HTTP status lines, and errors.
func Render(title, command string, lines []string) Page {
	maxLen := utf8.RuneCountInString("$ " + command)
	var b strings.Builder
	if command != "" {
		fmt.Fprintf(&b, `<span class="prompt">$</span> <span class="cmd">%s</span>`+"\n", html.EscapeString(command))
	}
	for _, l := range lines {
		l = strings.TrimRight(ansi.ReplaceAllString(l, ""), "\r\n")
		if n := utf8.RuneCountInString(l); n > maxLen {
			maxLen = n
		}
		fmt.Fprintf(&b, `<span class="%s">%s</span>`+"\n", class(l), html.EscapeString(l))
	}
	n := len(lines)
	if command != "" {
		n++
	}
	w := int(float64(maxLen)*charPx) + 2*padPx + 24
	if w < 760 {
		w = 760
	}
	h := chromePx + 2*padPx + n*lineHeight + 8
	page := fmt.Sprintf(tmpl, fontPx, lineHeight, padPx, html.EscapeString(title), b.String())
	return Page{HTML: page, Width: w, Height: h}
}

func class(l string) string {
	t := strings.TrimSpace(l)
	switch {
	case strings.HasPrefix(t, "--- PASS"), strings.HasPrefix(t, "ok "), strings.HasPrefix(t, "PASS"),
		strings.HasPrefix(t, "✔"), strings.Contains(t, " 200 OK"), strings.HasPrefix(t, "✅"):
		return "pass"
	case strings.HasPrefix(t, "--- FAIL"), strings.HasPrefix(t, "FAIL"), strings.HasPrefix(t, "✘"),
		strings.HasPrefix(t, "::error"), strings.HasPrefix(t, "❌"):
		return "fail"
	case strings.HasPrefix(t, "--- SKIP"), strings.HasPrefix(t, "HTTP/1.1 4"), strings.HasPrefix(t, "HTTP/1.1 5"):
		return "warn"
	case strings.HasPrefix(t, "=== "), strings.HasPrefix(t, "#"):
		return "dim"
	}
	return "out"
}

const tmpl = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><style>
html,body{margin:0;background:#0d1117}
.win{margin:0;background:#0d1117;font-family:Menlo,"DejaVu Sans Mono",monospace}
.bar{height:44px;display:flex;align-items:center;gap:8px;padding:0 16px;background:#161b22;border-bottom:1px solid #30363d}
.dot{width:12px;height:12px;border-radius:50%%}
.title{color:#8b949e;font:13px -apple-system,Helvetica,sans-serif;margin-left:12px}
pre{margin:0;font-size:%dpx;line-height:%dpx;padding:%dpx;white-space:pre;color:#c9d1d9}
.prompt{color:#3fb950}.cmd{color:#e6edf3;font-weight:bold}
.pass{color:#3fb950}.fail{color:#f85149}.warn{color:#d29922}.dim{color:#6e7681}.out{color:#c9d1d9}
</style></head><body><div class="win">
<div class="bar"><span class="dot" style="background:#ff5f57"></span><span class="dot" style="background:#febc2e"></span><span class="dot" style="background:#28c840"></span><span class="title">%s</span></div>
<pre>%s</pre></div></body></html>
`
