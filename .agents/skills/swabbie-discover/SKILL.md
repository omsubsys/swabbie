---
name: swabbie-discover
description: Turns a short software brief into repeatable desktop usability scenarios by exploring real workflows with Codex Computer Use. Use when asked to discover Swabbie scenarios, explore a desktop app for friction, or turn a product description into executable user scenarios.
---

# Discover Swabbie scenarios

1. Identify the product, intended user, common task, target app/build, and disposable fixture from the brief and repo instructions. Read the existing scenario IDs and tasks so exploration covers new behavior. Pick up to three high-value user goals unless asked for another scope. Prefer a core workflow, a realistic handoff between apps, or a recoverable error.
2. With native **Codex Computer Use**, try the chosen goals in the allowed fixture. Reset to a known state between tasks. Record visible state, workflows a user would actually attempt, unclear UI, and the first divergence between expected and actual behavior. Use terminal access only for fixture setup and evidence, never to bypass the UI. Apply the target repo's constraints; for omsubsys see [fixture setup](../swabbie/references/omsubsys.md). If Computer Use or the fixture is unavailable, label any proposals as **untested** and report the blocker.
3. Convert the useful workflows into scenario JSON in `scenarios/`. Keep any untested proposals in the reply as drafts pending a fixture run. Look at `scenarios/catalogue.json` for the format. Write a natural-language `task`, resettable `setup` steps, independently observable `criteria`, and `max_actions` from 1 to 40. Give each scenario a unique ID. For a file result, use `verify_files` with a criterion ID, an output path relative to the fixture root, and exact expected text. Make expected behavior describe the user goal even when exploration found that it currently fails.
4. Run `go run . validate SCENARIO.json` for each new scenario. Summarize the workflows you observed, with references to any recorded evidence and friction. For a scored run, use `$swabbie` with a fresh fixture. If asked to fix a finding, pass it through that skill's reproduction and repair workflow; exploratory notes alone are not a fix handoff.
