# Scrub records

Create a suite directory with `mktemp -d runs/scrub-XXXXXXXX` after `mkdir -p runs`. Keep the suite `report.md` and `handoff.md` there. Under it, create a fresh `run-XXXXXXXX/` with its own `report.md` for each attempt, including reproduction. Link the reports when a candidate is tested in a later scrub. Keep all records local under the ignored `runs/` directory.

## Scenario attempt

Record:

- **Identity:** scenario path and id; target repo, revision/build and worktree path; fixture and reset state; app names or IDs.
- **Attempt:** ordered UI actions with the observable results, starting and final states, first divergence, recovery attempts, action count and stop reason (`completed`, `budget`, or `blocked`). Record friction even if all criteria pass. If recording elapsed time, label it as end-to-end observation including agent/tool latency, unless measured independently.
- **Evidence:** use paths for exported screenshots or references accessible to the recipient when the client exposes saved captures. Cite the initial state, failures, and final result where relevant. An observation you cannot share is still useful in the action log; the judge must mark a visual criterion unverified when it can't inspect the necessary evidence. Include file preflight results and comparison exit codes with diagnostics. Capture only data needed for the task.
- **Verdict:** include one row per criterion with `pass`, `fail`, or `unverified`, its reason, and cited evidence. File checks decide their own criteria. An explicit failure makes the overall verdict `fail`; all criteria passing makes it `pass`; otherwise use `inconclusive`. Record `blocked` separately as the run status if the attempt couldn't start or continue; it is not itself proof of a product failure.

## Suite report

List every selected scenario with its initial verdict and status, attempt and reproduction links, and any blocker or friction. Preserve the first observed failure when it does not recur. Link the handoff and summarize totals for pass, fail, inconclusive, and blocked runs, counting blocked status separately.

## Fix handoff

In `handoff.md`, link the suite report and give each fix-ready finding an identifier using its scenario and criterion IDs. Group multiple criteria only when the evidence shows the same divergence, and list each affected ID. Include:

- Absolute scenario and target repo paths, tested revision or exact candidate worktree and state, and the fixture and reset instructions needed to run the same build. If the original build is dirty or its source is unknown, first reproduce on an identifiable baseline. For a loop candidate, use its recorded worktree and pre-edit state for the next repair.
- Minimal UI steps, expected and actual behavior, first divergence, and absolute paths or accessible references for the original and reproduced evidence.
- The unchanged criterion or criteria the implementer must satisfy. Assign a dedicated worktree before the agent edits. If none exists yet, record the source revision and leave worktree assignment to the repair runner.

When no finding qualifies, say so and link the report for any blockers, intermittent failures, or missing evidence.
