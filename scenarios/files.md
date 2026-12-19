# Copy a file to Linux and back

ID: `file-round-trip` · Action budget: 36

## Setup

Use a fresh disposable folder shared by the Mac and guest. Open it in Finder and in the guest file manager launched through omsubsys. Open a separate empty guest-local test folder.

Put a copy of [swabbie-source.txt](../fixtures/swabbie-source.txt) in a local Finder folder outside the share. Open a new empty local folder named **Swabbie Evidence**, also outside the share. Identify its absolute path for the file check.

## Task

In Finder, copy `swabbie-source.txt` into the share. In the guest file manager, copy it from the share into the guest-local test folder. Rename only that local copy to `swabbie-return.txt` and copy it back through the share. In Finder, copy the returned file from the share into Swabbie Evidence and leave it visible.

## Criteria

- `guest_copy`: The trace shows the copy from the share into the guest-local folder and the rename there.
- `returned`: Swabbie Evidence contains a new regular file named `swabbie-return.txt` with the exact source bytes.

## File check

- Criterion: `returned`
- Reference: [fixtures/swabbie-source.txt](../fixtures/swabbie-source.txt)
- Output folder: Swabbie Evidence
- Output name: `swabbie-return.txt`
