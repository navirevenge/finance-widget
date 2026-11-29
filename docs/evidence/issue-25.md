# Evidence: #25 Evidence docs per issue, with a CI gate

> **Status:** ✅ All acceptance criteria met · PR [#26](https://github.com/navirevenge/finance-widget/pull/26) · tests run on commit `b8ed582` · 2026-11-29

## Summary

Every issue now ends with verifiable evidence, and CI enforces it.

- **`tools/evidence`** (Go, standard library only) provides one command with three subcommands:
  - `evidence report` turns `go test -json` output into the acceptance table below and a terminal screenshot.
  - `evidence term` renders any command output as a terminal window for screenshots.
  - `evidence check` is the CI gate.
- **`scripts/evidence/`**: `go-report.sh` produces a Go module's evidence in one command; `shoot.sh` takes screenshots with headless Chrome.
- **CI**: new **Evidence tool** job (tests the tooling) and **Evidence doc** job (the gate). Both feed **CI result**, which branch protection requires. The gate re-runs when a PR description is edited, and reads the description from an environment variable so PR text can't inject shell commands.
- **`docs/evidence/README.md`**: the rule, test naming (`TestAcceptanceIssue<N>` with one subtest per checkbox), commands and the doc template.
- **Backfill**: [`issues-1-3.md`](issues-1-3.md) documents the already-closed #1–#3.

## Acceptance criteria

| # | Acceptance criterion | Automated test | Result | Time |
|---|---|---|---|---|
| 1 | Gate passes a PR whose closed issue has a complete evidence doc | `TestAcceptanceIssue25/Gate_passes_a_PR_whose_closed_issue_has_a_complete_evidence_doc` (`gate`) | ✅ Pass | 0.00s |
| 2 | Gate fails when the doc is missing | `TestAcceptanceIssue25/Gate_fails_when_the_doc_is_missing` (`gate`) | ✅ Pass | 0.00s |
| 3 | Gate fails when a required section is missing | `TestAcceptanceIssue25/Gate_fails_when_a_required_section_is_missing` (`gate`) | ✅ Pass | 0.02s |
| 4 | Gate fails when a linked screenshot file is missing | `TestAcceptanceIssue25/Gate_fails_when_a_linked_screenshot_file_is_missing` (`gate`) | ✅ Pass | 0.01s |
| 5 | Gate fails when the doc reports a failing criterion | `TestAcceptanceIssue25/Gate_fails_when_the_doc_reports_a_failing_criterion` (`gate`) | ✅ Pass | 0.00s |
| 6 | Gate ignores PRs that close no issue, and handles several closing keywords | `TestAcceptanceIssue25/Gate_ignores_PRs_that_close_no_issue,_and_handles_several_closing_keywords` (`gate`) | ✅ Pass | 0.00s |
| 7 | Report generator renders passing and failing acceptance tests correctly | `TestAcceptanceIssue25/Report_generator_renders_passing_and_failing_acceptance_tests_correctly` (`gotest`) | ✅ Pass | 0.00s |

**7 / 7 acceptance tests passed.** Full run: 12 passed, 0 failed, 0 skipped · `cd tools/evidence && go test -race -count=1 ./...` · commit `b8ed582`

Criteria checked outside the test suite:

| # | Acceptance criterion | Evidence | Result |
|---|---|---|---|
| 8 | All of the above are automated tests that run in CI | **Evidence tool** job runs `go test -race ./...` on every PR touching `tools/` (screenshot 2) | ✅ Verified |
| 9 | Evidence docs exist for this issue and for #1–#3 | This file and [`issues-1-3.md`](issues-1-3.md); the **Evidence doc** job checks this file on PR #26 | ✅ Verified |
| 10 | Gate blocks a real PR with no evidence doc | PR #26's first push had no doc: **Evidence doc** and **CI result** failed while every other job passed (screenshots 2 and 3) | ✅ Verified |

## How to reproduce

```sh
# Acceptance tests and this doc's table + screenshot
scripts/evidence/go-report.sh 25 tools/evidence

# Run the gate locally the way CI does
cd tools/evidence
PR_BODY="Closes #25" go run ./cmd/evidence check -root ../..   # passes
PR_BODY="Closes #999" go run ./cmd/evidence check -root ../..  # fails: docs/evidence/issue-999.md is missing
```

## Screenshots

**1. Acceptance tests for #25: 7/7 passed**

![Acceptance tests for issue 25](img/issue-25-evidence.png)

**2. The gate failing PR #26 in real CI before this doc existed.** Every other job passed; **Evidence doc** failed, so **CI result** failed and the merge was blocked.

![CI run on PR 26 with Evidence doc failing](img/issue-25-ci-gate-fails-pr26.png)

**3. The gate's output from that run**

![Evidence doc job output](img/issue-25-gate-blocks-missing-doc.png)

## Notes

- **Signed-out screenshots.** Headless Chrome isn't signed in to GitHub, so job logs show "Sign in to view logs". Logs are fetched with `gh api` and rendered with `evidence term` instead, as in screenshot 3.
- **Repo size.** Screenshots are 2× PNGs, about 0.7 MB per issue. If that becomes a problem, they can be compressed or moved to Git LFS.
- **Swift.** `evidence report` reads Go test output only. #5 (FinanceKit) will extend it to read `swift test` results.
