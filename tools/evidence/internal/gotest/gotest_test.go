package gotest

import (
	"strings"
	"testing"
)

// A trimmed real `go test -json` stream: two criteria pass, one fails, one is
// skipped, plus an unrelated test and some non-JSON build output.
const stream = `# github.com/x/y [build output]
{"Action":"run","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue9"}
{"Action":"output","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue9","Output":"=== RUN   TestAcceptanceIssue9\n"}
{"Action":"run","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue9/Total_is_361600"}
{"Action":"output","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue9/Total_is_361600","Output":"    --- PASS: TestAcceptanceIssue9/Total_is_361600 (0.01s)\n"}
{"Action":"pass","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue9/Total_is_361600","Elapsed":0.01}
{"Action":"run","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue9/Edit_gives_340000"}
{"Action":"fail","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue9/Edit_gives_340000","Elapsed":0.2}
{"Action":"run","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue9/Runs_on_device"}
{"Action":"skip","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue9/Runs_on_device","Elapsed":0}
{"Action":"fail","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue9","Elapsed":0.3}
{"Action":"run","Package":"github.com/x/api/e","Test":"TestAcceptanceIssue9/Second_package_criterion"}
{"Action":"pass","Package":"github.com/x/api/e","Test":"TestAcceptanceIssue9/Second_package_criterion","Elapsed":0.05}
{"Action":"pass","Package":"github.com/x/api/e","Test":"TestAcceptanceIssue9","Elapsed":0.05}
{"Action":"run","Package":"github.com/x/api/d","Test":"TestUnrelated"}
{"Action":"pass","Package":"github.com/x/api/d","Test":"TestUnrelated","Elapsed":0}
{"Action":"pass","Package":"github.com/x/api/d","Test":"TestAcceptanceIssue90/Other_issue","Elapsed":0}
`

func TestAcceptanceIssue25(t *testing.T) {
	t.Run("Report generator renders passing and failing acceptance tests correctly", func(t *testing.T) {
		rep, err := Parse(strings.NewReader(stream), 9)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(rep.Acceptance); got != 4 {
			t.Fatalf("acceptance tests = %d, want 4 (issue 90 must not count): %+v", got, rep.Acceptance)
		}
		if rep.AllPassed() {
			t.Error("AllPassed() = true with a failure and a skip")
		}
		md := rep.Markdown("go test ./...", "abc1234")
		for _, want := range []string{
			"| 1 | Total is 361600 | `TestAcceptanceIssue9/Total_is_361600` (`d`) | ✅ Pass | 0.01s |",
			"| 2 | Edit gives 340000 |",
			"| ❌ Fail | 0.20s |",
			"| 3 | Runs on device |",
			"| ❌ Skipped |",
			"| 4 | Second package criterion | `TestAcceptanceIssue9/Second_package_criterion` (`e`) | ✅ Pass |",
			"**2 / 4 acceptance tests passed.** Full run: 5 passed, 2 failed, 1 skipped · `go test ./...` · commit `abc1234`",
		} {
			if !strings.Contains(md, want) {
				t.Errorf("markdown is missing %q\n%s", want, md)
			}
		}
		lines := strings.Join(rep.TerminalLines(), "\n")
		if !strings.Contains(lines, "--- PASS: TestAcceptanceIssue9/Total_is_361600") || !strings.Contains(lines, "❌ 2/4 acceptance tests passed") {
			t.Errorf("terminal lines:\n%s", lines)
		}

		empty, _ := Parse(strings.NewReader(stream), 77)
		if empty.AllPassed() || !strings.Contains(empty.Markdown("", ""), "❌ Missing") {
			t.Error("a run with no acceptance tests must not count as passing")
		}
	})
}

func TestAllPassedWhenEveryCriterionPasses(t *testing.T) {
	rep, err := Parse(strings.NewReader(stream), 90)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.AllPassed() {
		t.Fatal("want all passed")
	}
}
