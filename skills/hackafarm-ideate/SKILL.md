---
name: hackafarm-ideate
description: "Trigger: brainstorm hackathon ideas, compare concepts, score ideas, find magic moment. Generate and deterministically rank rubric-aligned ideas grounded in market intel."
license: Apache-2.0
metadata: { author: "hackafarm", version: "1.0" }
---

# HackaFarm Ideate

## Activation Contract
Activate during ideation, brainstorming, concept comparison, pivot decisions, or selection of the winning Magic Moment.

## Hard Rules
- Ground every candidate idea in `brief.market_intel` (exploit a real competitor weakness or low-saturation winning angle).
- Generate 5–8 materially distinct ideas before selecting one.
- Optimize for actual `brief.json` rubric weights and targeted sponsor bounties, never generic novelty.
- Reject ideas whose Magic Moment cannot be proven live on screen in under 15 seconds.
- Always score deterministically through `hackafarm_add_idea`.

## Decision Gates
1. If `brief.market_intel.winning_angles` is empty and web access exists, run `hackafarm-recon` research first.
2. Does the idea deliver a visible Magic Moment in <=15 seconds with zero brittle setup?
3. Can a complete vertical slice ship before `feature_freeze_at`?
4. Does it naturally combine the main track with 1–2 sponsor bounties?

## Execution Steps
1. Read `brief.json` (`rubric`, `bounties`, `judges`, `market_intel`), team mode, and remaining hours.
2. Propose 5–8 distinct candidates spanning different winning angles; include one-liner, 15s Magic Moment, target bounties, concrete risks, feasibility, demo impact, and per-criterion rubric scores.
3. Penalize external approval blockers, paid API walls, complex auth, hardware flakiness, or multi-screen sprawl.
4. Persist and score each idea via `hackafarm_add_idea`.
5. Compare the top 2 finalists head-to-head against judge personas and competitor differentiation.
6. Select the winner with `hackafarm_select_idea` and route immediately into `hackafarm-grill` to stress-test assumptions before freezing `blueprint.json`.

## Output Contract
Return ranked ideas with deterministic scores, selected idea id, winning 15s Magic Moment, top risks, why it beats existing competitors, and prompt to begin `hackafarm-grill`.

## References
- MCP tools `hackafarm_get_context`, `hackafarm_add_idea`, `hackafarm_select_idea`
- Next phase skill: `hackafarm-grill`
