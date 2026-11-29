package term

import (
	"strings"
	"testing"
)

func TestRenderEscapesAndColours(t *testing.T) {
	p := Render("t", "curl x", []string{"\x1b[32m--- PASS: A\x1b[0m", "<script>", "--- FAIL: B", "HTTP/1.1 405 Method Not Allowed"})
	for _, want := range []string{`class="pass">--- PASS: A<`, "&lt;script&gt;", `class="fail">--- FAIL: B`, `class="warn">HTTP/1.1 405`} {
		if !strings.Contains(p.HTML, want) {
			t.Errorf("missing %q", want)
		}
	}
	if p.Width < 760 || p.Height < 100 {
		t.Errorf("size %dx%d", p.Width, p.Height)
	}
	long := Render("t", "", []string{strings.Repeat("x", 200)})
	if long.Width <= 760 {
		t.Errorf("long line should widen the page, got %d", long.Width)
	}
}
