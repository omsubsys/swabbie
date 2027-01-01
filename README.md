# Swabbie

Swabbie runs repeatable desktop workflow tests. Codex Computer Use drives each scenario, a separate agent judges the evidence, and each suite produces a report and a fix handoff. The optional repair loop assigns fixes to an implementation agent and retests the candidate through the same workflows.

## Start in Codex Desktop

Open this checkout as a Codex project. Enable [Computer Use](https://developers.openai.com/codex/computer-use) and approve the app when prompted. On macOS, grant Codex the requested Screen Recording and Accessibility permissions. Use a disposable profile, guest, or test account. Swabbie uses your Codex session and the skills in this checkout. There’s nothing to build or install for Swabbie itself.

| What you want | Prompt |
| --- | --- |
| Run the suite | `$swabbie-scrub Run the scenarios against the sibling omsubsys checkout.` |
| Check a known workflow | `$swabbie-scrub Run scenarios/catalogue.md.` |
| Test, fix, and retest | `$swabbie-scrub-loop Run scenarios/catalogue.md and fix reproduced failures.` |
| Discover workflows from a brief | `$swabbie-discover omsubsys runs Linux apps in Mac windows. Explore first-run and catalogue flows in omsubsys Lab.` |

Scrub runs all scenarios by default. Pass scenario paths or IDs to run a subset. If Computer Use or a fixture is unavailable, Scrub records the blocker and continues with eligible scenarios. Discovery labels untested proposals as drafts. Existing `$swabbie` prompts still work.

## Fixtures

| Scenario | Preparation |
| --- | --- |
| [Catalogue search](scenarios/catalogue.md) | Use `./scripts/agent-ui catalogue` in the sibling omsubsys checkout. This is the quickest disposable run. |
| [Chrome inventory lookup](scenarios/chrome.md) | Use a disposable connected guest with Chrome. Stage `fixtures/swabbie-fixture.html` at `/tmp/swabbie-fixture.html` in the guest. |
| [LibreOffice Calc order entry](scenarios/excel.md) | Open a new blank spreadsheet in LibreOffice Calc through omsubsys. |
| [Clipboard round trip](scenarios/clipboard.md) | Prepare two host TextEdit documents and a guest editor window. |
| [File round trip](scenarios/files.md) | Prepare Finder, a guest file manager, and an externally configured share. Give Swabbie the path to the empty local result directory. |

Reset the fixture for each attempt. The omsubsys Lab simulates app launches; only the catalogue scenario can run in the Lab.

## Evidence and repairs

Each scrub writes `report.md` and `handoff.md` under `runs/scrub-*/`, which Git ignores. The report links the UI trace, available captures, and per-criterion verdicts. The handoff lists reproduced product failures with the tested revision, exact UI steps, evidence, and acceptance criteria. A blocked run or missing evidence leaves the relevant criteria unverified.

Scrub Loop hands one finding at a time to the implementation agent in an isolated product worktree. It retests the selected scenarios from the candidate build and uses the new handoff to pick the next fix. By default it attempts each finding once and stops repairs for that target if a fix cannot be verified or introduces a confirmed regression. The loop report links each implementation and retest. Candidates stay in their worktrees for review.

## Write a scenario

Copy [catalogue.md](scenarios/catalogue.md) into a new Markdown file under `scenarios/`. Give it a unique ID and an action budget. Describe the starting state in **Setup**, the user’s goal in **Task**, and the observable outcomes in **Criteria**. Use the [scenario checklist](.agents/skills/swabbie-scrub/references/scenario.md) to review the file.

For exact file evidence, follow the [file round trip](scenarios/files.md) example. Swabbie checks that the output is absent before the run and uses the system `cmp` utility afterward to compare it byte-for-byte with the original fixture.

## Blood e2e test layer

`e2e/` is a technology-neutral e2e runner written in [Blood](https://github.com/anomalyco/blood). Scenarios describe user-visible outcomes, adapters own the guest stack, and the runner executes one against the other. Replacing X11/Xvfb with Wayland, a VM, or a remote server is an adapter change, not a scenario rewrite.

| Layer | Path | Responsibility |
| --- | --- | --- |
| Model | `e2e/model.blood` | Capabilities, steps, outcomes and report types. |
| Seam | `e2e/fixture.blood` | `Fixture` service every guest adapter implements. |
| Scenarios | `e2e/scenarios.blood` | Neutral scenarios plus capability requirements. |
| Runner | `e2e/runner.blood` | Capability checks, start/reset/stop lifecycle and step assertions. |
| Report | `e2e/report.blood` | Stable CLI lines and exit status. |
| Reference adapter | `e2e/memory_fixture.blood` | Deterministic in-memory fixture with no dependencies. |
| CLI | `main.blood` | Select adapter/scenarios and print the report. |
| Tests | `e2e/*_tests.blood` | Adapter, runner, report and scenario catalogue coverage. |

Run it from the repository root:

```sh
./scripts/e2e --list        # list scenarios and required capabilities
./scripts/e2e               # run all scenarios against the default adapter
./scripts/e2e --scenario key-   # run matching ids only
blood test                  # runner, adapter and report tests
```

`blood run swabbie.main -- ...` is equivalent if you already have `blood` on `PATH`. The runner exits `0` when nothing failed or was blocked, `1` when a scenario failed or the guest was unavailable, and `2` for usage errors.

### Add or replace a guest adapter

Implement `swabbie.e2e.fixture.Fixture` as a layer, provide it in `main.blood` (and add its `--adapter` branch), and run the same scenarios with `runner.run_selected`. Adapters declare supported capabilities in `info()`; the runner skips scenarios whose requirements are missing, so partial adapters stay useful while the guest technology is in flux. Use `e2e/memory_fixture.blood` as the executable reference for exact titles, sizes, pixels, events and error mapping. Tests can also provide a forwarding layer to inject failures without touching the real adapter.
