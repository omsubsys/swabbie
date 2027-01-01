# omsubsys fixtures

Use the target checkout's `AGENTS.md` for setup and fixture controls. In the sibling layout, Swabbie is `../swabbie` from the product checkout.

- **Lab:** Use the target checkout's `./scripts/agent-ui catalogue` or `./scripts/agent-ui fresh`. Launch it via the development shell, then select the **omsubsys Lab** app (`dev.omarchy.omsubsys.lab`) in Computer Use. Use a fresh Lab per attempt. Its simulated launch proves catalogue selection only.
- **Real guest:** Chrome, LibreOffice Calc, clipboard and file transfer need a disposable connected guest and the setup in each scenario. Use a dedicated test profile or Mac approved for real-guest testing, keep live machines and accounts out of the run, and use only the test windows. File transfer uses an externally configured share. If the target checkout's instructions permit only Lab interaction in this environment, record real-guest scenarios as blocked there.
- **Candidate build:** Stop the previous fixture using its own documented controls before opening the candidate. For Lab, launch `scripts/agent-ui` from the candidate worktree. For a real guest, use the documented disposable build and start procedure from the target repo; point Computer Use at the new app only after establishing it came from the candidate.
