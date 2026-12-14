---
name: hackafarm
description: "Trigger: hackafarm, hackathon workflow, hackathon strategy, win hackathon. Orchestrate any HackaFarm phase by reading .hackafarm state and routing to the right specialized skill."
license: Apache-2.0
metadata: { author: "hackafarm", version: "1.0" }
---

# HackaFarm Orchestrator

## Activation Contract
Activate whenever working in a project containing `.hackafarm/` or when the user mentions hackathon strategy, market recon, idea grilling, demo planning, preflight, judging, tasks, or sponsor bounties.

## Hard Rules
- Never bypass the current phase without explaining the deadline risk.
- Treat `.hackafarm/*.json` as the shared source of truth across humans and agents.
- Prefer MCP tools (`hackafarm_*`); fall back to `hackafarm <cmd> --json` when MCP is unavailable.
- Do not mutate frozen blueprint contracts unless the user explicitly unfreezes scope.

## Decision Gates
1. Read context with `hackafarm_get_context` or `hackafarm status --json`.
2. Route by `config.current_phase` and user intent:
   - `recon` -> `hackafarm-recon` (rules, rubric, web market research, past winners, angles)
   - `ideate` -> `hackafarm-ideate` (5–8 scored ideas) -> `hackafarm-grill` (Socratic stress-test before blueprint)
   - `blueprint` -> `hackafarm-blueprint` (freeze vertical slice, `?demo=1`, contracts, ownership)
   - `build` / `polish` / `package` -> `hackafarm-demo` (Demo Mode, UX polish, E2E, HyperFrames video)
   - `judge` -> `hackafarm-judge` (3-persona adversarial review, 15 Q&A, preflight gate)
3. If the user asks to challenge or refine an idea at any point ("grill me"), route directly to `hackafarm-grill`.
4. If `is_feature_freeze` or `is_early_submit_window` is true, prioritize demo reliability, evidence, preflight blockers, and submission packaging over new features.

## Execution Steps
1. Load status, active time block, rubric/bounty coverage, and next action.
2. Invoke the matching specialized skill.
3. Execute the highest-leverage step for winning the rubric.
4. Persist every state change through MCP or CLI so the War Room updates live.
5. Report state delta, blockers, and exact next action.

## Output Contract
Return: current phase, deadline risk, actions performed, persisted state delta, blockers, and exact next action.

## References
- `hackafarm-recon`, `hackafarm-ideate`, `hackafarm-grill`, `hackafarm-blueprint`, `hackafarm-demo`, `hackafarm-judge`
- MCP resource `hackafarm://state`
