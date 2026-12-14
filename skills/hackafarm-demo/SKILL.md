---
name: hackafarm-demo
description: "Trigger: Build and harden the deterministic hackathon demo, polish the product experience, verify end-to-end flows, and prepare the video demo."
license: Apache-2.0
metadata: { author: "hackafarm", version: "1.0" }
---

# HackaFarm Demo

## Activation Contract
Activate during build, polish, package, demo-mode implementation, visual refinement, end-to-end verification, rehearsal, or video preparation.

## Hard Rules
- Demo Mode must be deterministic, seeded, resettable, and resilient to network or account failure.
- Never improvise a fragile live path when a verified deterministic path exists.
- Preserve the frozen vertical slice; polish clarity before adding scope.
- Verify the exact judge-visible path end-to-end before recording.

## Decision Gates
1. Does `demo_mode_path` load without credentials or unexpected state?
2. Is the Magic Moment visible within 15 seconds?
3. Are loading, empty, error, and retry states intentional?
4. Does the visual design reinforce the product story rather than decorate it?

## Execution Steps
1. Implement deterministic seed data, reset hooks, stable clocks where needed, and graceful external-service fallbacks.
2. Polish hierarchy, typography, spacing, motion, accessibility, and responsive behavior using the `impeccable` or `frontend-design` skills when available.
3. Verify critical flows end-to-end; capture screenshots or logs as evidence.
4. Rehearse the 180-second pitch segments against the real product.
5. Prepare video handoff using the `hyperframes` skill when available.
6. Update rubric and sponsor evidence after each verified proof.
7. Run preflight and eliminate blockers.

## Output Contract
Return verified demo steps, deterministic guarantees, remaining failure modes, polish changes, evidence locations, pitch timing, and preflight status.

## References
- `impeccable`, `frontend-design`, `hyperframes`
- MCP tools `hackafarm_run_preflight`, `hackafarm_save_submission`
