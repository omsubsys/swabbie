# Run record

Create a new directory with `mktemp -d runs/run-XXXXXXXX` after `mkdir -p runs`, and keep the report in `report.md`. On retest, use a separate directory and link both reports. Keep all run records local; `runs/` is ignored by Git.

Record:

- **Identity:** scenario path and id; target repo, revision/build and worktree path; fixture and reset state; app names or IDs.
- **Attempt:** ordered UI actions with the observable results, starting and final states, first divergence, recovery attempts, action count and stop reason (`completed`, `budget`, or `blocked`). Record friction even if all criteria pass. If recording elapsed time, label it as end-to-end observation including agent/tool latency, unless measured independently.
- **Evidence:** use paths for exported screenshots or references accessible to the recipient when the client exposes saved captures. Cite the initial state, failures, and final result where relevant. An observation you cannot share is still useful in the action log; the judge must mark a visual criterion unverified when it can't inspect the necessary evidence. Include file preflight results and comparison exit codes with diagnostics. Capture only data needed for the task.
- **Verdict:** include one row per criterion with `pass`, `fail`, or `unverified`, its reason, and cited evidence. File checks decide their own criteria. An explicit failure makes the overall verdict `fail`; all criteria passing makes it `pass`; otherwise use `inconclusive`. Record `blocked` separately as the run status if the attempt couldn't start or continue; it is not itself proof of a product failure.
- **Handoff (if authorized):** link `handoff.md`, implementation feedback, and the rerun report. A worker report is implementation evidence; the new UI verdict comes from the rerun.
