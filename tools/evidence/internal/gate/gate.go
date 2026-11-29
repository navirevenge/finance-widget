// Package gate is the CI check that a PR closing an issue includes that
// issue's evidence doc, and that the doc is complete and shows no failures.
package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// RequiredSections must each appear as a "## " heading.
var RequiredSections = []string{"Summary", "Acceptance criteria", "How to reproduce", "Screenshots"}

// GitHub's closing keywords: close(s/d), fix(es/ed), resolve(s/d).
var closingRef = regexp.MustCompile(`(?i)\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?)\s*:?\s+#(\d+)\b`)

// ClosingIssues returns the issue numbers a PR description closes, sorted and
// de-duplicated. "Part of #4" and plain "#4" are not closing references.
func ClosingIssues(body string) []int {
	seen := map[int]bool{}
	var out []int
	for _, m := range closingRef.FindAllStringSubmatch(body, -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}

// DocPath is where issue n's evidence doc lives, relative to the repo root.
func DocPath(n int) string { return fmt.Sprintf("docs/evidence/issue-%d.md", n) }

var (
	imageLink = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	heading2  = regexp.MustCompile(`(?m)^## +(.+?)\s*$`)
	heading1  = regexp.MustCompile(`(?m)^# +(.+?)\s*$`)
)

// CheckDoc returns every problem with issue n's evidence doc under root.
// An empty result means it passes.
func CheckDoc(root string, n int) []string {
	rel := DocPath(n)
	data, err := os.ReadFile(filepath.Join(root, rel))
	if os.IsNotExist(err) {
		return []string{fmt.Sprintf("%s is missing: this PR closes #%d, so it needs an evidence doc (see docs/evidence/README.md)", rel, n)}
	}
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", rel, err)}
	}
	doc := string(data)
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, rel+": "+fmt.Sprintf(format, args...)) }

	if h := heading1.FindStringSubmatch(doc); h == nil || !regexp.MustCompile(fmt.Sprintf(`#%d\b`, n)).MatchString(h[1]) {
		add("the first \"# \" heading must name issue #%d", n)
	}

	sections := map[string]string{}
	locs := heading2.FindAllStringSubmatchIndex(doc, -1)
	for i, l := range locs {
		end := len(doc)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		sections[strings.TrimSpace(doc[l[2]:l[3]])] = doc[l[1]:end]
	}
	for _, s := range RequiredSections {
		if _, ok := sections[s]; !ok {
			add("missing section \"## %s\"", s)
		}
	}

	if body, ok := sections["Acceptance criteria"]; ok {
		rows := 0
		for _, line := range strings.Split(body, "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "|") || strings.HasPrefix(line, "|---") || strings.HasPrefix(line, "| ---") {
				continue
			}
			if strings.Contains(line, "Acceptance criterion") || strings.Contains(line, "| Criterion") {
				continue // header row
			}
			rows++
			switch {
			case strings.Contains(line, "❌"):
				add("a criterion did not pass: %s", line)
			case !strings.Contains(line, "✅"):
				add("a criterion has no ✅ result: %s", line)
			}
		}
		if rows == 0 {
			add("\"## Acceptance criteria\" has no table rows")
		}
	}

	if body, ok := sections["Screenshots"]; ok {
		local := 0
		for _, m := range imageLink.FindAllStringSubmatch(body, -1) {
			if !isRemote(m[1]) {
				local++
			}
		}
		if local == 0 {
			add("\"## Screenshots\" has no committed screenshot (link an image under docs/evidence/img/)")
		}
	}

	dir := filepath.Dir(filepath.Join(root, rel))
	for _, m := range imageLink.FindAllStringSubmatch(doc, -1) {
		if isRemote(m[1]) {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(m[1]))); err != nil {
			add("linked screenshot %s does not exist", m[1])
		}
	}
	return problems
}

func isRemote(link string) bool {
	return strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://")
}

// Check runs CheckDoc for every issue the PR body closes.
func Check(root, prBody string) (closes []int, problems []string) {
	closes = ClosingIssues(prBody)
	for _, n := range closes {
		problems = append(problems, CheckDoc(root, n)...)
	}
	return closes, problems
}
