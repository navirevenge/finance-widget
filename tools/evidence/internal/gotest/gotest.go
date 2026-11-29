// Package gotest summarises a `go test -json` stream for an evidence doc.
//
// Acceptance tests are named TestAcceptanceIssue<N> with one subtest per
// acceptance criterion, e.g.
//
//	t.Run("Allocation total is 361600", ...)
//
// Go turns spaces in subtest names into underscores; they are turned back
// into spaces for the doc, so criteria should not contain underscores.
package gotest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
)

type event struct {
	Action  string
	Package string
	Test    string
	Output  string
	Elapsed float64
}

// Result is one acceptance criterion's test.
type Result struct {
	Package   string
	Test      string // full name, e.g. TestAcceptanceIssue4/Allocation_total_is_361600
	Criterion string
	Status    string // pass, fail, skip, or "" if it never finished
	Elapsed   float64
	order     int
}

// Report is everything the doc needs.
type Report struct {
	Issue      int
	Acceptance []Result
	Output     []string // verbose output of the acceptance tests, in order
	Passed     int      // all tests and subtests in the run
	Failed     int
	Skipped    int
}

// Parse reads a go test -json stream.
func Parse(r io.Reader, issue int) (*Report, error) {
	prefix := fmt.Sprintf("TestAcceptanceIssue%d/", issue)
	parent := strings.TrimSuffix(prefix, "/")
	rep := &Report{Issue: issue}
	byKey := map[string]*Result{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	n := 0
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 || line[0] != '{' {
			continue // build output, etc.
		}
		var e event
		if err := json.Unmarshal(line, &e); err != nil {
			return nil, fmt.Errorf("parse go test -json: %w", err)
		}
		if e.Test == "" {
			continue
		}
		switch e.Action {
		case "pass":
			rep.Passed++
		case "fail":
			rep.Failed++
		case "skip":
			rep.Skipped++
		}
		inAcceptance := e.Test == parent || strings.HasPrefix(e.Test, prefix)
		if inAcceptance && e.Action == "output" {
			rep.Output = append(rep.Output, strings.TrimRight(e.Output, "\n"))
		}
		if !strings.HasPrefix(e.Test, prefix) || strings.Count(e.Test, "/") != 1 {
			continue
		}
		key := e.Package + " " + e.Test
		res := byKey[key]
		if res == nil {
			n++
			res = &Result{
				Package:   e.Package,
				Test:      e.Test,
				Criterion: strings.ReplaceAll(strings.TrimPrefix(e.Test, prefix), "_", " "),
				order:     n,
			}
			byKey[key] = res
		}
		switch e.Action {
		case "pass", "fail", "skip":
			res.Status = e.Action
			res.Elapsed = e.Elapsed
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	for _, r := range byKey {
		rep.Acceptance = append(rep.Acceptance, *r)
	}
	sort.Slice(rep.Acceptance, func(i, j int) bool { return rep.Acceptance[i].order < rep.Acceptance[j].order })
	return rep, nil
}

// AllPassed reports whether there is at least one acceptance test and every
// one of them passed.
func (r *Report) AllPassed() bool {
	if len(r.Acceptance) == 0 {
		return false
	}
	for _, a := range r.Acceptance {
		if a.Status != "pass" {
			return false
		}
	}
	return true
}

func icon(status string) string {
	switch status {
	case "pass":
		return "✅ Pass"
	case "skip":
		return "❌ Skipped"
	case "fail":
		return "❌ Fail"
	}
	return "❌ Did not finish"
}

// Markdown renders the acceptance table and a one-line summary. command and
// commit describe how and where the run happened.
func (r *Report) Markdown(command, commit string) string {
	var b strings.Builder
	b.WriteString("| # | Acceptance criterion | Automated test | Result | Time |\n")
	b.WriteString("|---|---|---|---|---|\n")
	ok := 0
	for i, a := range r.Acceptance {
		if a.Status == "pass" {
			ok++
		}
		fmt.Fprintf(&b, "| %d | %s | `%s` (`%s`) | %s | %.2fs |\n",
			i+1, a.Criterion, a.Test, path.Base(a.Package), icon(a.Status), a.Elapsed)
	}
	if len(r.Acceptance) == 0 {
		fmt.Fprintf(&b, "| – | No `TestAcceptanceIssue%d` tests ran | – | ❌ Missing | – |\n", r.Issue)
	}
	fmt.Fprintf(&b, "\n**%d / %d acceptance tests passed.** Full run: %d passed, %d failed, %d skipped",
		ok, len(r.Acceptance), r.Passed, r.Failed, r.Skipped)
	if command != "" {
		fmt.Fprintf(&b, " · `%s`", command)
	}
	if commit != "" {
		fmt.Fprintf(&b, " · commit `%s`", commit)
	}
	b.WriteString("\n")
	return b.String()
}

// TerminalLines is the acceptance tests' verbose output followed by a summary
// line, ready for term.Render.
func (r *Report) TerminalLines() []string {
	lines := append([]string(nil), r.Output...)
	ok := 0
	for _, a := range r.Acceptance {
		if a.Status == "pass" {
			ok++
		}
	}
	mark := "✅"
	if !r.AllPassed() {
		mark = "❌"
	}
	lines = append(lines, "", fmt.Sprintf("%s %d/%d acceptance tests passed (full run: %d passed, %d failed, %d skipped)",
		mark, ok, len(r.Acceptance), r.Passed, r.Failed, r.Skipped))
	return lines
}
