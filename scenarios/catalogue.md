# Recover from an empty catalogue search

ID: `catalogue-search` · Action budget: 14

## Setup

Start a fresh `./scripts/agent-ui catalogue` in the omsubsys checkout. Put the Lab window on the main display.

## Task

In omsubsys Lab, search for `no such app`. After seeing the empty result, clear the search, find Code Editor using the keyboard and press Return to launch it. Leave the result visible.

## Criteria

- `empty`: The catalogue shows no results for `no such app`.
- `launch`: The trace shows keyboard selection of Code Editor and Return. The Lab displays a simulated launch of Code Editor.
