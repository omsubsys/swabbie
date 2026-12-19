# Swabbie

Swabbie turns desktop workflows into repeatable usability scenarios. Codex Computer Use drives the interface, a separate Codex agent judges the evidence, and an optional implementation agent fixes reproduced findings in the product's own Git worktree. Swabbie then reruns the same scenario against the candidate.

## Start in Codex Desktop

Open this checkout as a Codex project. Enable [Computer Use](https://developers.openai.com/codex/computer-use) and approve the app when prompted. On macOS, grant Codex the requested Screen Recording and Accessibility permissions. Use a disposable profile, guest, or test account. Go 1.25 or later is needed for scenario validation and exact-file checks.

| What you want | Prompt |
| --- | --- |
| Discover workflows from a brief | `$swabbie-discover omsubsys runs Linux apps in Mac windows. Explore first-run and catalogue flows in omsubsys Lab.` |
| Check a known workflow | `$swabbie run scenarios/catalogue.json against the sibling omsubsys checkout.` |
| Delegate a fix and retest | `$swabbie run scenarios/catalogue.json. If you reproduce a product bug, delegate the fix and rerun against the candidate.` |

If Computer Use or the fixture is unavailable, Swabbie reports what is blocked. Headless Codex or shell automation is not a substitute for the desktop run. This workflow uses your Codex session rather than a separate model API key.

## Fixtures

| Scenario | Preparation |
| --- | --- |
| `scenarios/catalogue.json` | Use `./scripts/agent-ui catalogue` in the sibling omsubsys checkout. This is the quickest disposable run. |
| `scenarios/chrome.json` | Use a disposable connected guest with Chrome. Stage `fixtures/swabbie-fixture.html` at `/tmp/swabbie-fixture.html` in the guest. |
| `scenarios/excel.json` | Open a blank Excel for the web workbook in guest Chrome under a disposable test account. |
| `scenarios/clipboard.json` | Prepare two host TextEdit documents and a guest editor window as defined in the scenario. |
| `scenarios/files.json` | Prepare Finder, a guest file manager, and an externally configured share. Give Swabbie the empty local result directory as the file-check root. |

The `setup` field describes the starting state for each scenario. Reset it for each attempt. The omsubsys Lab simulates app launches; it cannot stand in for real guest tests.

## Evidence and repairs

Runs are recorded under `runs/`, which is ignored by Git. A run records what the driver tried, what it saw, and why each criterion passed, failed, or could not be verified. The judge needs access to the relevant captures to independently verify a visual criterion. Missing evidence is inconclusive; a stopped or blocked attempt alone is not a product failure.

Repair is opt-in. Swabbie reproduces the failure, creates an isolated product worktree, and hands the implementation agent the failure evidence and acceptance criterion. The implementation agent returns the changed paths, tests and results, and how to run the candidate. Swabbie records that response and retests the unchanged scenario against the candidate build. The candidate stays in its worktree for review.

## Scenario JSON and Go helpers

A scenario has `id`, `task`, `setup`, `criteria`, and `max_actions` (1–40). Each criterion has a unique `id` and a `description` of the expected outcome. Write the task as a user goal and include fixture reset steps separately.

For objective file evidence, add an optional `verify_files` array. An entry looks like `{"criterion":"returned","path":"receipt.txt","text":"expected\n"}`. The relative path must be absent before the run; afterward the file must be regular and match the exact bytes.

```sh
go run . validate scenarios/catalogue.json
go build .
./swabbie check-files -phase before -root /path/to/result-folder scenarios/files.json
./swabbie check-files -phase after -root /path/to/result-folder scenarios/files.json
go test ./...
```

File checks emit JSON. The built binary exits `0` when all checks pass, `1` for a failed check, `2` for a command/setup error, and `3` when no check fails but at least one cannot be verified.
