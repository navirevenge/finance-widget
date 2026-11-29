# Evidence docs

Every issue ends with **verifiable evidence** that it's done, committed in the PR that closes it:

1. **Automated acceptance tests** (for code): one test per acceptance checkbox in the issue, run in CI.
2. **Screenshots**: test runs, command output, CI runs, and (once there's UI) the app and widget.
3. **An evidence doc**, `docs/evidence/issue-<N>.md`, that ties each criterion to its proof.

CI enforces it: the **Evidence doc** job fails any PR whose description says `Closes #N` (or `Fixes` / `Resolves`) unless `docs/evidence/issue-<N>.md` exists, has the required sections, links screenshots that are committed, and shows ✅ for every criterion. `CI result` then fails, and branch protection blocks the merge. PRs that say `Part of #N` aren't gated.

## Acceptance tests

Name them after the issue, with one subtest per criterion, worded like the checkbox:

```go
func TestAcceptanceIssue4(t *testing.T) {
	t.Run("Allocation total is 361600", func(t *testing.T) { ... })
	t.Run("A POST gets 405", func(t *testing.T) { ... })
}
```

The report turns `Allocation_total_is_361600` back into "Allocation total is 361600", so avoid underscores in criteria. A skipped acceptance test counts as not passed.

## Generating evidence (Go)

```sh
scripts/evidence/go-report.sh 4 api
```

This runs `go test -race ./...` in `api/`, writes the acceptance table to `docs/evidence/generated/issue-4-api.md` and a terminal screenshot to `docs/evidence/img/issue-4-api.png`, and exits non-zero if any acceptance test failed.

Other screenshots:

```sh
# Command output as a terminal window
curl -si localhost:8080/v1/dashboard | go run ./tools/evidence/cmd/evidence term \
  -title "curl" -cmd "curl -si localhost:8080/v1/dashboard" -html /tmp/curl.html   # prints WIDTHxHEIGHT
scripts/evidence/shoot.sh /tmp/curl.html docs/evidence/img/issue-4-curl.png <WIDTHxHEIGHT>

# A web page, e.g. the green CI run
scripts/evidence/shoot.sh https://github.com/navirevenge/finance-widget/actions/runs/<id> docs/evidence/img/issue-4-ci.png 1280x1400
```

Screenshots are taken at 2× for sharpness. `shoot.sh` uses headless Chrome (set `CHROME=` if it's not in `/Applications`).

## Template

The gate requires the `#N` in the title and the four `##` sections marked *(required)*.

```markdown
# Evidence: #N <issue title>

> **Status:** ✅ All acceptance criteria met · PR #<pr> · commit `<sha>` · <date>

## Summary            (required)
What changed and why, in a few lines. Link the issue and PR.

## Acceptance criteria   (required)
| # | Acceptance criterion | Automated test | Result | Time |
|---|---|---|---|---|
| 1 | ... | `TestAcceptanceIssueN/...` | ✅ Pass | 0.01s |
(paste the generated table; criteria proven by a screenshot say so in the test column)

## How to reproduce     (required)
The exact commands to re-run the tests and checks.

## Screenshots          (required)
![Acceptance tests](img/issue-N-api.png)

## Notes
Deviations from the issue, known gaps, follow-ups.
```

`docs/evidence/generated/` holds the raw generated tables, kept so the doc's table can be diffed against the run that produced it.
