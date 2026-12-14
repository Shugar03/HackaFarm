---
name: hackafarm-blueprint
description: "Trigger: Freeze a hackathon vertical slice, deterministic demo mode, API contracts, architecture, ownership paths, and explicit out-of-scope decisions."
license: Apache-2.0
metadata: { author: "hackafarm", version: "1.0" }
---

# HackaFarm Blueprint

## Activation Contract
Activate before implementation, during architecture planning, when defining contracts, when scope is drifting, or before freezing the build plan.

## Hard Rules
- Freeze the smallest end-to-end vertical slice that proves the Magic Moment.
- Define Demo Mode (`?demo=1` unless configured otherwise) before coding UI flows.
- Every team member needs explicit owned paths in team mode.
- Out-of-scope items must be written down, not implied.
- After freezing, implementation must not expand contracts casually.

## Decision Gates
1. Can the vertical slice be completed before feature freeze?
2. Is every external dependency mockable or seeded in Demo Mode?
3. Are API contracts precise enough for parallel agents?
4. Are file ownership boundaries disjoint and testable?

## Execution Steps
1. Load selected idea and constraints.
2. Write title, one-liner, Magic Moment, stack, vertical slice, and out-of-scope list.
3. Specify deterministic Demo Mode: seed data, reset behavior, fallback path, permissions, network independence, and exact demo clicks.
4. Define API contracts with method, path, request, response, owner, and frozen status.
5. Assign ownership paths for team mode.
6. Log consequential decisions with rationale.
7. Freeze via `hackafarm_freeze_blueprint` only after all gates pass.

## Output Contract
Produce a frozen or freeze-ready `blueprint.json`, a contract list, ownership map, excluded scope, Demo Mode spec, and the first build tasks derived directly from the slice.

## References
- MCP tools `hackafarm_freeze_blueprint`, `hackafarm_log_decision`, `hackafarm_upsert_task`
- `blueprint.json`, `config.json`
