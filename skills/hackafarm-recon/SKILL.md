---
name: hackafarm-recon
description: "Trigger: hackathon recon, analyze rules, market research, past winners, find winning angles, decode judges and sponsor bounties into brief.json."
license: Apache-2.0
metadata: { author: "hackafarm", version: "1.0" }
---

# HackaFarm Recon & Market Intelligence

## Activation Contract
Activate during the recon phase or whenever hackathon rules, judging rubrics, sponsor bounties, past winners, market competitors, or uncrowded winning angles must be researched and structured.

## Hard Rules
- Actively use web search and page-fetch tools whenever internet access is available; do not wait passively if public hackathon pages, past Devpost/DoraHacks winners, judge bios, or competitor products can be researched directly.
- Separate verified facts (with URLs in `market_intel.sources`) from inference; never invent hard rules or fake statistics.
- Normalize rubric weights to ~100 when source weights are stated.
- Explicitly flag saturated vs. low-saturation tracks and sponsor bounties.

## Decision Gates
1. If the user provides only a hackathon name or URL, fetch the rules/prizes page AND search past edition winners before asking questions.
2. If rules are private or behind login, ask the user for the pasted text while still running external market/competitor research.
3. If two rules conflict, record the stricter constraint as a hard rule and note the conflict in `brief.notes`.

## Execution Steps
1. Extract theme, track, deadline, submission URL, video limit, hard rules, judging criteria with weights, judges, and sponsor bounties.
2. Run active web intelligence:
   - **Past winners:** find 3–5 winners from prior editions (or similar sponsor tracks) to detect what judges actually reward.
   - **Competitors & market gaps:** identify 3–5 existing products/OSS tools and their exact weaknesses.
   - **Citable pain stats:** collect 2–4 real, sourced statistics usable in the 20-second pitch hook.
   - **Judge psychology:** look up public bios/posts of named judges to infer what excites or annoys them.
   - **Winning angles:** synthesize 3–5 concrete angles rated by saturation (`low`, `medium`, `high`).
3. Persist structured rules/rubric/bounties/judges via `hackafarm_save_brief`.
4. Persist market findings via `hackafarm_save_market_intel`.
5. Summarize the highest-ROI Track + Sponsor combos and hand off to `hackafarm-ideate`.

## Output Contract
Produce persisted `brief.json` (including populated `market_intel`) plus a crisp intelligence briefing: non-negotiables, scoring levers, top low-saturation angles, competitor gaps, and recommended track/bounty targets.

## References
- MCP tools `hackafarm_get_context`, `hackafarm_save_brief`, `hackafarm_save_market_intel`
- Next phase skill: `hackafarm-ideate`
