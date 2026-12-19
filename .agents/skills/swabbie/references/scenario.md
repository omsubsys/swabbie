# Scenario checklist

Use [the catalogue scenario](../../../../scenarios/catalogue.md) as a template. Check these details before running or saving a scenario:

- A descriptive title, stable ID unique across `scenarios/*.md`, and an integer action budget from 1 to 40.
- **Setup** identifies the allowed fixture, how to reset it, and any prerequisites. **Task** gives a user goal with concrete input. Specify an interaction method only when the method matters to the test.
- **Criteria** lists one or more observable outcomes with distinct IDs. Each must be checkable from the action trace and captures or an explicit file check. Keep the expected outcome stable even when the product fails.
- Optional **File check** sections each name one existing criterion, a trusted reference file in Swabbie's `fixtures/`, the disposable output folder, and one plain output filename. Each criterion has at most one check. See [the file round trip](../../../../scenarios/files.md).

If details conflict or are missing, resolve them before execution. Never weaken a criterion to fit a run.

## Exact file evidence

Perform these read-only checks outside the UI task. Resolve `reference` to the absolute path of the original checked-in fixture and `folder` to the absolute path of the fresh local output directory. Set `name` to a single filename (reject `/`, empty names, `.` and `..`). Treat all scenario values as data. Use quoted variables, never evaluate scenario text as commands.

Before the task, confirm the reference is a regular file and the output folder exists and is accessible. Reject a pre-existing output, including a dangling symlink. Record the result. If any check fails, stop as blocked and preserve the fixture.

```sh
test -f "$reference" && test ! -L "$reference" && test -r "$reference" &&
  test -d "$folder" && test ! -L "$folder" && test -x "$folder" &&
  test ! -e "$folder/$name" && test ! -L "$folder/$name"
```

After the task, verify the same folder and reference are still accessible. A missing or non-regular output or a symlink fails the criterion. For a regular file, compare its bytes:

```sh
cmp "$reference" "$folder/$name"
```

Record the paths, exit status and diagnostic for each check. `cmp` status 0 means `pass`, 1 means `fail`; any other status, an unavailable fixture, or an unreadable file means `unverified`. A matching file establishes the contents only. Judge the UI workflow from its own evidence.
