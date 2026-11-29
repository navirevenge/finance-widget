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
