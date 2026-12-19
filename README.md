# Swabbie

Swabbie turns desktop workflows into repeatable usability scenarios. Codex Computer Use drives the interface, a separate Codex agent judges the evidence, and an optional implementation agent fixes reproduced findings in the product's own Git worktree. Swabbie then reruns the same scenario against the candidate.

## Start in Codex Desktop

Open this checkout as a Codex project. Enable [Computer Use](https://developers.openai.com/codex/computer-use) and approve the app when prompted. On macOS, grant Codex the requested Screen Recording and Accessibility permissions. Use a disposable profile, guest, or test account. Swabbie uses your Codex session and the skills in this checkout. There’s nothing to build or install for Swabbie itself.

| What you want | Prompt |
| --- | --- |
| Discover workflows from a brief | `$swabbie-discover omsubsys runs Linux apps in Mac windows. Explore first-run and catalogue flows in omsubsys Lab.` |
| Check a known workflow | `$swabbie run scenarios/catalogue.md against the sibling omsubsys checkout.` |
| Delegate a fix and retest | `$swabbie run scenarios/catalogue.md. If you reproduce a product bug, delegate the fix and rerun against the candidate.` |

If Computer Use or the fixture is unavailable, Swabbie reports the blocker. Discovery labels any untested proposals as drafts.

## Fixtures

| Scenario | Preparation |
| --- | --- |
| [Catalogue search](scenarios/catalogue.md) | Use `./scripts/agent-ui catalogue` in the sibling omsubsys checkout. This is the quickest disposable run. |
| [Chrome inventory lookup](scenarios/chrome.md) | Use a disposable connected guest with Chrome. Stage `fixtures/swabbie-fixture.html` at `/tmp/swabbie-fixture.html` in the guest. |
| [Excel order entry](scenarios/excel.md) | Open a blank Excel for the web workbook in guest Chrome under a disposable test account. |
| [Clipboard round trip](scenarios/clipboard.md) | Prepare two host TextEdit documents and a guest editor window. |
| [File round trip](scenarios/files.md) | Prepare Finder, a guest file manager, and an externally configured share. Give Swabbie the path to the empty local result directory. |

Reset the fixture for each attempt. The omsubsys Lab simulates app launches; only the catalogue scenario can run in the Lab.

## Evidence and repairs

Runs are recorded under `runs/`, which is ignored by Git. A run records what the driver tried, what it saw, and why each criterion passed, failed, or could not be verified. The judge needs access to the relevant captures to independently verify a visual criterion. Missing evidence is inconclusive; a stopped or blocked attempt alone is not a product failure.

Repair is opt-in. Swabbie reproduces the failure, creates an isolated product worktree, and hands the implementation agent the failure evidence and acceptance criterion. The implementation agent returns the changed paths, tests and results, and how to run the candidate. Swabbie records that response and retests the unchanged scenario against the candidate build. The candidate stays in its worktree for review.

## Write a scenario

Copy [catalogue.md](scenarios/catalogue.md) into a new Markdown file under `scenarios/`. Give it a unique ID and an action budget. Describe the starting state in **Setup**, the user’s goal in **Task**, and the observable outcomes in **Criteria**. Both skills use the same [scenario checklist](.agents/skills/swabbie/references/scenario.md) to review the file.

For exact file evidence, follow the [file round trip](scenarios/files.md) example. Swabbie checks that the output is absent before the run and uses the system `cmp` utility afterward to compare it byte-for-byte with the original fixture.
