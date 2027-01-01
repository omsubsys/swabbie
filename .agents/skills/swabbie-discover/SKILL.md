---
name: swabbie-discover
description: Turns a short software brief into repeatable desktop usability scenarios by exploring real workflows with Codex Computer Use. Use when asked to discover Swabbie scenarios, explore a desktop app for friction, or turn a product description into executable user scenarios.
---

# Discover Swabbie scenarios

1. Identify the product, intended user, common task, target app/build, and disposable fixture from the brief and repo instructions. Read the existing scenario IDs and tasks so exploration covers new behavior. Pick up to three high-value user goals unless asked for another scope. Prefer a core workflow, a realistic handoff between apps, or a recoverable error.
2. With native **Codex Computer Use**, try the chosen goals in the allowed fixture. Reset to a known state between tasks. Record visible state, workflows a user would actually attempt, unclear UI, and the first divergence between expected and actual behavior. Use terminal access only for fixture setup and evidence, never to bypass the UI. Apply the target repo's constraints. For omsubsys, see [fixture setup](../swabbie-scrub/references/omsubsys.md). If Computer Use or the fixture is unavailable, label any proposals as **untested** and report the blocker.
3. Turn each observed workflow into a Markdown file in `scenarios/` using the [scenario checklist](../swabbie-scrub/references/scenario.md). Check each file against the checklist before saving. Keep untested proposals in the reply as drafts pending a fixture run.
4. Summarize the observed workflows, linking the new files, evidence and friction. For a scored run and fix handoff, use [Swabbie Scrub](../swabbie-scrub/SKILL.md) with a fresh fixture. If the user asks to fix a finding, use [Swabbie Scrub Loop](../swabbie-scrub-loop/SKILL.md) to reproduce, repair, and verify it.
