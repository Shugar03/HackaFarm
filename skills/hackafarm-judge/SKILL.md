---
name: hackafarm-judge
description: "Trigger: Run adversarial mock judging, stress-test rubric evidence and sponsor claims, generate tough judge Q&A, and enforce preflight before submission."
license: Apache-2.0
metadata: { author: "hackafarm", version: "1.0" }
---

# HackaFarm Judge

## Activation Contract
Activate during judge rehearsal, final packaging, submission review, Q&A preparation, scoring estimation, or whenever the user asks whether the project is ready.

## Hard Rules
- Evaluate strictly against `brief.json`; do not invent a friendlier rubric.
- Use three adversarial personas: Technical Engineer, VC/Business Judge, Sponsor DevRel.
- Reward only demonstrated evidence, not intentions.
- Do not declare submission-ready while preflight blockers remain.

## Decision Gates
1. Is every rubric criterion backed by concrete evidence?
2. Does each targeted bounty satisfy code, README, and video evidence?
3. Can the team answer hostile feasibility, business, architecture, security, and sponsor-integration questions?
4. Does preflight pass with zero blockers?

## Execution Steps
1. Load state, brief, blueprint, submission, deploy evidence, and preflight report.
2. Score independently as each persona using exact rubric ids and weights.
3. List strengths, gaps, and the single highest-leverage fix for each persona.
4. Estimate total score and identify scoring variance.
5. Generate 15 tough likely judge questions with concise confident answers.
6. Record results through `hackafarm_record_judge_report`.
7. Run `hackafarm_run_preflight`; fix blockers or explicitly stop submission.

## Output Contract
Produce persona scorecards, estimated total, prioritized fix-first list, 15 Q&A entries, submission readiness verdict, preflight blockers/warnings, and exact final actions.

## References
- MCP tools `hackafarm_record_judge_report`, `hackafarm_run_preflight`
- `brief.json`, `submission.json`, `blueprint.json`
