package gate

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const goodDoc = `# Evidence: #7 Example issue

## Summary
Did the thing.

## Acceptance criteria
| # | Acceptance criterion | Automated test | Result | Time |
|---|---|---|---|---|
| 1 | Builds | ` + "`TestAcceptanceIssue7/Builds`" + ` | ✅ Pass | 0.01s |
| 2 | Badge shows | Screenshot | ✅ Verified | – |

## How to reproduce
` + "```sh\ngo test ./...\n```" + `

## Screenshots
![tests](img/issue-7-tests.png)
`

// repo writes an evidence doc (and optionally its screenshot) into a temp repo.
func repo(t *testing.T, issue int, doc string, withImage bool) string {
	t.Helper()
	root := t.TempDir()
	p := filepath.Join(root, DocPath(issue))
	if err := os.MkdirAll(filepath.Join(filepath.Dir(p), "img"), 0o755); err != nil {
		t.Fatal(err)
	}
	if doc != "" {
		if err := os.WriteFile(p, []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if withImage {
		if err := os.WriteFile(filepath.Join(filepath.Dir(p), "img", "issue-7-tests.png"), []byte("png"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func wantProblem(t *testing.T, problems []string, substr string) {
	t.Helper()
	for _, p := range problems {
		if strings.Contains(p, substr) {
			return
		}
	}
	t.Errorf("want a problem mentioning %q, got %q", substr, problems)
}

func TestAcceptanceIssue25(t *testing.T) {
	t.Run("Gate passes a PR whose closed issue has a complete evidence doc", func(t *testing.T) {
		closes, problems := Check(repo(t, 7, goodDoc, true), "Adds X.\n\nCloses #7.")
		if !reflect.DeepEqual(closes, []int{7}) || len(problems) != 0 {
			t.Fatalf("closes %v, problems %q", closes, problems)
		}
	})

	t.Run("Gate fails when the doc is missing", func(t *testing.T) {
		_, problems := Check(repo(t, 7, "", false), "Closes #7")
		wantProblem(t, problems, "docs/evidence/issue-7.md is missing")
	})

	t.Run("Gate fails when a required section is missing", func(t *testing.T) {
		for _, s := range RequiredSections {
			doc := strings.Replace(goodDoc, "## "+s+"\n", "## Something else\n", 1)
			_, problems := Check(repo(t, 7, doc, true), "Closes #7")
			wantProblem(t, problems, `missing section "## `+s+`"`)
		}
		doc := strings.Replace(goodDoc, "# Evidence: #7", "# Evidence", 1)
		_, problems := Check(repo(t, 7, doc, true), "Closes #7")
		wantProblem(t, problems, "must name issue #7")
	})

	t.Run("Gate fails when a linked screenshot file is missing", func(t *testing.T) {
		_, problems := Check(repo(t, 7, goodDoc, false), "Closes #7")
		wantProblem(t, problems, "linked screenshot img/issue-7-tests.png does not exist")

		noShots := strings.Replace(goodDoc, "![tests](img/issue-7-tests.png)", "(none)", 1)
		_, problems = Check(repo(t, 7, noShots, true), "Closes #7")
		wantProblem(t, problems, "has no committed screenshot")
	})

	t.Run("Gate fails when the doc reports a failing criterion", func(t *testing.T) {
		doc := strings.Replace(goodDoc, "| ✅ Pass |", "| ❌ Fail |", 1)
		_, problems := Check(repo(t, 7, doc, true), "Closes #7")
		wantProblem(t, problems, "a criterion did not pass")

		doc = strings.Replace(goodDoc, "| ✅ Pass |", "| TODO |", 1)
		_, problems = Check(repo(t, 7, doc, true), "Closes #7")
		wantProblem(t, problems, "has no ✅ result")
	})

	t.Run("Gate ignores PRs that close no issue, and handles several closing keywords", func(t *testing.T) {
		for _, body := range []string{"", "Part of #7", "See #7 and #8", "Closes nothing"} {
			if got := ClosingIssues(body); len(got) != 0 {
				t.Errorf("%q: closes %v, want none", body, got)
			}
		}
		body := "Fixes #3, resolves #12.\nCLOSES #3\ncloses: #1\nfixed #5 and Resolved #8"
		if got, want := ClosingIssues(body), []int{1, 3, 5, 8, 12}; !reflect.DeepEqual(got, want) {
			t.Errorf("ClosingIssues = %v, want %v", got, want)
		}
		// Every closed issue is checked, not just the first.
		_, problems := Check(repo(t, 7, goodDoc, true), "Closes #7, closes #9")
		wantProblem(t, problems, "docs/evidence/issue-9.md is missing")
	})
}

func TestRemoteImagesAreNotRequiredOnDisk(t *testing.T) {
	doc := goodDoc + "\n![ci](https://example.com/ci.png)\n"
	if _, problems := Check(repo(t, 7, doc, true), "Closes #7"); len(problems) != 0 {
		t.Fatalf("problems %q", problems)
	}
}
