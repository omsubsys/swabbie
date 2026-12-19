# Swabbie

Swabbie is a Go usability test runner for [omsubsys](https://github.com/omsubsys/omsubsys). Give it a user task and observable success criteria. A vision model tries the task through the macOS desktop, using screenshots, mouse clicks, and keyboard input. A separate model call judges the results from the recorded evidence. Swabbie saves a report and screenshots so a human can verify the verdict and see where the workflow got stuck.

## Run one scenario

Use a logged-in macOS desktop with a US keyboard layout and an isolated test profile or Mac. Grant the app launching Swabbie (e.g. Terminal) **Accessibility** and **Screen & System Audio Recording** permissions, then restart that app. Put the fixture windows on the main display. The models receive screenshots of that entire display; keep unrelated windows, notifications, and private data out of the test session.

Build with Go 1.25 or later:

```sh
go build .
./swabbie validate scenarios/catalogue.json
```

In a separate terminal, start the disposable fixture:

```sh
cd ../omsubsys
./scripts/agent-ui catalogue
```

From the Swabbie directory, set `OPENAI_API_KEY` (or `SWABBIE_API_KEY`) and run:

```sh
./swabbie run -driver gpt-4.1-mini -judge gpt-4.1 scenarios/catalogue.json
```

Use model IDs available to your account. Both must accept image inputs and JSON mode via `/chat/completions`. Set `SWABBIE_BASE_URL` (or `-base-url`) for another OpenAI-compatible provider, and `SWABBIE_DRIVER_MODEL` and `SWABBIE_JUDGE_MODEL` to set defaults. Focus the fixture during the three-second countdown. Only one Swabbie run can drive the desktop at once; leave it alone until the run ends. Use `swabbie run -h` for the deadline, capture delay, and output options.

## Included scenarios

| Scenario | Fixture |
| --- | --- |
| `catalogue.json` | omsubsys Lab with a simulated app catalogue. Tests a no-results search and keyboard launch. |
| `chrome.json` | Disposable connected guest with Chrome; stage `fixtures/swabbie-fixture.html` at `/tmp/swabbie-fixture.html` in the guest. |
| `excel.json` | A blank Excel for the web workbook already open in guest Chrome under a disposable test account. |
| `clipboard.json` | Two host TextEdit documents and a guest editor window. Tests text clipboard transfer in both directions. |
| `files.json` | Finder, a guest file manager, and an externally configured shared folder. Tests the round trip through that share; omsubsys does not currently provide native file shares. Pass `-evidence-root` pointing at the empty local result folder. |

Read the `setup` field before each run. Swabbie does not provision guests, sign in, or stage scenario data. Reset the fixture before rerunning.

## Write a scenario

A scenario JSON file defines `id`, `task`, `setup`, `criteria`, and `max_actions` (1–40). Write `task` as a request a user might make, and list operator preparation in `setup`. Each criterion has a unique `id` and a `description` of something the judge can verify. The driver receives the task and its own history; it does not receive the scoring rubric. The judge receives the scenario, action log, and initial and post-action screenshots. It cites screenshots for visual pass/fail decisions and reports any visible friction.

For a deterministic check, add `verify_files` with entries such as `{"criterion":"returned","path":"receipt.txt","text":"expected\n"}`. The path must be relative to `-evidence-root` and absent at the start. Swabbie checks the final regular file for exact byte equality and uses that result for the named criterion.

## Interpret a run

Each run creates `runs/run-*/report.json` and numbered JPEG screenshots. The report includes model names, action counts, the driver's stop reason, per-action model and input durations, judge duration, and total elapsed time. These timings describe the test harness and include model delays; they do not isolate omsubsys latency.

| Exit | Meaning |
| --- | --- |
| `0` | Every criterion passed. |
| `1` | At least one criterion failed. |
| `2` | The runner could not complete, for example because of missing permissions, a bad model response, or a deadline. |
| `3` | No criterion failed, but at least one could not be verified. |

A driver's claim of completion is not a verdict. A blocked or budget-limited attempt still goes to the judge. Inspect the screenshots alongside the report when a finding is unclear.

`go test ./...` exercises the runner with a fixture desktop and a mock model API. Live UI runs require macOS and configured model access.
