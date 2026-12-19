# Edit a line across Mac and Linux

ID: `clipboard-round-trip` · Action budget: 26

## Setup

Open two plain-text TextEdit documents, Source and Returned. Reset Source to exactly `Swabbie clipboard 42` and leave Returned empty. Open a blank Linux text editor through omsubsys. Arrange the three windows with their titles accessible on the main display.

## Task

Copy the entire line from Source and paste it into the guest editor. Append ` - checked` there. Copy the revised line and paste it into Returned. Use the clipboard for both transfers and leave the returned line visible.

## Criteria

- `into_guest`: The trace shows a copy from Source and a paste into the guest editor, which displays `Swabbie clipboard 42`.
- `back_to_host`: The trace shows a copy from the guest and a paste into Returned, which displays `Swabbie clipboard 42 - checked`.
