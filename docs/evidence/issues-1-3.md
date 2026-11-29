# Evidence: #1–#3 setup, CI and contract (backfill)

> **Status:** ✅ All acceptance criteria met · closed before the evidence rule existed, documented afterwards on 2026-11-29 · [#1](https://github.com/navirevenge/finance-widget/issues/1) · [#2](https://github.com/navirevenge/finance-widget/issues/2) · [#3](https://github.com/navirevenge/finance-widget/issues/3)

## Summary

| Issue | What it delivered | PR |
|---|---|---|
| [#1](https://github.com/navirevenge/finance-widget/issues/1) Dev environment and scaffold | Xcode 27.2, iPhone simulators, XcodeGen, Go; repo layout, `.gitignore`, README | [#20](https://github.com/navirevenge/finance-widget/pull/20) |
| [#2](https://github.com/navirevenge/finance-widget/issues/2) CI with GitHub Actions | Path-filtered Go, FinanceKit, iOS and contract jobs, the aggregate **CI result** check, branch protection, README badge | [#21](https://github.com/navirevenge/finance-widget/pull/21), [#22](https://github.com/navirevenge/finance-widget/pull/22) (blocked demo) |
| [#3](https://github.com/navirevenge/finance-widget/issues/3) Contract | Fixture with the real $3,616 split, JSON Schema, field docs, bundled copy in FinanceKit | [#23](https://github.com/navirevenge/finance-widget/pull/23) |

These issues closed before automated acceptance tests were required. The **Evidence** column says what proves each criterion: **CI** (a job that runs on every PR), **Test** (a named automated test), or **Recorded** (a command run and screenshotted once).

## Acceptance criteria

| # | Issue | Acceptance criterion | Evidence | Result |
|---|---|---|---|---|
| 1 | #1 | `xcodebuild -version` prints an Xcode version | Recorded: Xcode 27.2 (27B52), screenshot 1 | ✅ Verified |
| 2 | #1 | `xcrun simctl list devices available \| grep iPhone` lists a simulator | Recorded: 6 iPhone simulators, screenshot 1 | ✅ Verified |
| 3 | #1 | `xcodegen --version`, `go version` work | Recorded: XcodeGen 2.49.0, Go 1.25.4, screenshot 1 | ✅ Verified |
| 4 | #1 | Layout, `.gitignore` and README skeleton committed | PR #20 merged; layout visible in screenshot 5 | ✅ Verified |
| 5 | #2 | All jobs green on `main` | CI: run on `main` at `7a49318`, screenshot 2 | ✅ Verified |
| 6 | #2 | A PR that breaks a Go test is blocked from merging | CI + branch protection: PR #22's failing test failed **Go API** and **CI result**, merge state `BLOCKED`, closed unmerged (screenshots 3, 4); `CI result` required with admins included (screenshot 6) | ✅ Verified |
| 7 | #2 | Badge shows in README | Screenshot 5: "CI passing" | ✅ Verified |
| 8 | #3 | Fixture committed; allocation rows sum to 361600 | Recorded: 361600, screenshot 7. Test from #4: `TestAllocationTotalExcludesComponents` | ✅ Verified |
| 9 | #3 | Schema documented in README (field table and the "totals are computed" rule) | Screenshot 8: `contract/README.md` rules and fields | ✅ Verified |
| 10 | #3 | `contract/dashboard.schema.json` committed and the fixture validates against it | CI: **Contract fixture in sync** runs `check-jsonschema` on every PR (screenshot 7). Test from #4: `TestSchemaAcceptsFixture` | ✅ Verified |
| 11 | #3 | Copied to `FinanceKit/Sources/FinanceKit/Resources/sample.json` (CI contract check passes) | CI: `cmp` in **Contract fixture in sync**, screenshot 7 | ✅ Verified |

## How to reproduce

```sh
# #1 toolchain
xcodebuild -version
xcrun simctl list devices available | grep iPhone
xcodegen --version && go version

# #2 branch protection and the latest main run
gh api repos/navirevenge/finance-widget/branches/main/protection
gh run list --branch main --workflow ci.yml --limit 1

# #3 contract (the same checks CI runs)
pip install check-jsonschema==0.40.0
check-jsonschema --check-metaschema contract/dashboard.schema.json
check-jsonschema --schemafile contract/dashboard.schema.json contract/dashboard.sample.json
cmp contract/dashboard.sample.json FinanceKit/Sources/FinanceKit/Resources/sample.json
```

## Screenshots

**1. #1: toolchain on this Mac**

![Toolchain versions](img/issues-1-3-toolchain.png)

**2. #2: all jobs green on `main`**

![CI run on main, all green](img/issues-1-3-ci-main-green.png)

**3. #2: PR #22's deliberately failing Go test fails Go API and CI result**

![CI run on PR 22 failing](img/issues-1-3-pr22-blocked.png)

**4. #2: PR #22 was closed without merging**

![PR 22 closed unmerged](img/issues-1-3-pr22-page.png)

**5. #2: README with the CI badge, and the #1 layout**

![README with CI passing badge](img/issues-1-3-readme-badge.png)

**6. #2: branch protection on `main`**

![Branch protection settings](img/issues-1-3-branch-protection.png)

**7. #3: schema and fixture validation in CI, bundled copy identical, total 361600**

![Contract checks](img/issues-1-3-contract.png)

**8. #3: `contract/README.md` rules and field table**

![Contract README](img/issues-1-3-contract-readme.png)

## Notes

- **Recorded evidence.** Criteria 1–3 are about this Mac's toolchain, so a test can't check them in CI. Once #7 adds the Xcode project, the **iOS build** job proves the toolchain on every PR.
- **Tests that arrive with #4.** `TestAllocationTotalExcludesComponents` and `TestSchemaAcceptsFixture` are in PR #24, so they aren't on `main` yet.
