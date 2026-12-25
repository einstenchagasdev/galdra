---
name: engagement-critic-verdict-taxonomy
description: "Defines the closed four-verdict Judiciary FSM (PASS, FAIL_IMPL, FAIL_SPEC, FAIL_SCOPE), Attempt #2 Anti-Loop Escalation, the zero -crt.md proliferation law, and the append-only Critic Verdict Log schema inside a.b.c.d-prx.md. Activate when emitting a Read-Only Micro-Critic or Macro-Critic ruling or appending a verdict before retry, escalation, or Coordinator seal."
---

# Verdict Taxonomy & Verdict Log Contract Skill

> Scope: Judiciary verdict contract defining the closed four-verdict FSM (`PASS`, `FAIL_IMPL`, `FAIL_SPEC`, `FAIL_SCOPE`), Attempt `#2` Anti-Loop Escalation, the `0` `-crt.md` file proliferation law, and the append-only `## Critic Verdict Log` schema persisted inside `a.b.c.d-prx.md`.

## Skill Binding

```yaml
trigger: "Emitting a Read-Only Micro-Critic or Macro-Critic ruling or appending a Critic verdict into a.b.c.d-prx.md prior to retry, escalation, or Coordinator seal"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Read-Only Verdict Emission (Critic: 0 write tools) -> Append-Only Ledger Persistence (Coordinator: sole writer of ## Critic Verdict Log inside a.b.c.d-prx.md)"
exit_gate: "Closed verdict (PASS, FAIL_IMPL, FAIL_SPEC, or FAIL_SCOPE) appended verbatim to ## Critic Verdict Log inside a.b.c.d-prx.md; 0 -crt.md files; Coordinator seal blocked unless terminal entry is PASS"
```

## 1. Closed Four-Verdict State Machine & Attempt `#2` Anti-Loop Escalation

Every Read-Only Critic evaluation emits **exclusively one** of four closed verdicts under the *Blocking-Only* rubric — never soft prose endorsements or conditional *"pass with follow-up fixes"*:

- **`PASS` (Seal Authorized — Zero Local `UNCERTIFIED`):** Frozen `-stg.md` `sha256sum` matches pre-dispatch baseline, $\Delta W \subseteq W(s_i)$, Out-of-Band Tier 1 (and Tier 2 for Macro-Critic) exited `0`, **100% of locally executable basal proofs are empirically observed (zero local `UNCERTIFIED` gaps)**, ONLY strictly post-push remote CI/CD checks (GitHub Actions / SLSA) remain under `uncertified:`, and 100% of Goal-Backward truths hold. Mechanically enforced by `guard.critic_seal_integrity` (`err_critic_seal_invalid`, `exit 2`).
- **`FAIL_SCOPE` (Blast-Radius / Write-Scope Breach — Immediate Revert & Halt):** Touched files breach declared `write_scope` ($\Delta W \setminus W(s_i) \neq \emptyset$) or mutate protected manifests, branches, or `frozen`/`sealed` nodes outside authorization.
  - *Routing:* Coordinator immediately reverts all unauthorized paths outside $W(s_i)$, appends `FAIL_SCOPE` to `## Critic Verdict Log`, and either re-dispatches strictly within $W(s_i)$ or halts for scope review (`0` silent `write_scope` expansion).
- **`FAIL_IMPL` (Blocking Implementation Defect — Spec Intact, Attempt `#2` Anti-Loop Escalation):** Frozen `-stg.md` contract is sound and $\Delta W \subseteq W(s_i)$, but the Worker introduced a functional defect, omitted a required negative/fail-before-fix test, left a stub/table/Backmatter defect, or left an unwired symbol.
  - *Routing & Anti-Loop Escalation:* `-prx.md` stays `mutability: living` (`status: pending-audit`) and Coordinator appends `FAIL_IMPL` to `## Critic Verdict Log`. On `attempt: 1`, dispatch a targeted Worker fix. On **`attempt: 2`**, if `FAIL_IMPL` repeats the **same broken invariant** or exhibits **zero semantic state delta** (stalled or oscillating patch), terminate blind retries immediately and escalate to Strategist / human circuit breaker (`0` wasted attempt `#3` spin). Even with monotonic progress across distinct defects, total attempts NEVER exceed `attempt <= 3`.
- **`FAIL_SPEC` (Specification Contradiction — Immediate Hard Halt):** Frozen `-stg.md` contradicts live repository/host reality or violates the epoch constitution `v<a>/a-stg.md`.
  - *Routing:* Immediate **Hard Halt** (`0` worker retries, `0` Coordinator architectural improvisation, `0` silent `-stg.md` edits). Coordinator logs `FAIL_SPEC` in `## Critic Verdict Log` and emits a `<= 10`-line diagnostic so the Strategist issues a superseding `-stg.md` (`supersedes:`) or pre-seal `fixes: a.b.c.d`.

## 2. Zero `-crt.md` Law & Append-Only `## Critic Verdict Log` Schema

To preserve the two-file `a.b.c.d-{stg,prx}.md` execution dyad, **creating separate `-crt.md` files is strictly forbidden (`0` `-crt.md` files)**.

Every `a.b.c.d-prx.md` contains an **append-only `## Critic Verdict Log`** written exclusively by the Coordinator. Prior `FAIL_SCOPE` or `FAIL_IMPL` entries are NEVER deleted or overwritten; each attempt appends a chronological fenced `yaml` entry:

````text
## Critic Verdict Log

```yaml
- attempt: 1
  critic_level: micro
  evaluated_at_utc: 2026-12-19T03:05:00Z
  stg_sha256: "<64-hex sha256 of frozen -stg.md>"
  delta_anchor: "<git commit/diff hash or GIT=NO tree sha256>"
  write_scope_check: PASS
  tier1_oracle_exit: 0
  verdict: FAIL_IMPL
  blocking_findings:
    - "internal/cli/dispatch.go:42 — unknown flag returned exit 1 instead of exit 2 (err_invalid_flag)"
  uncertified: []
- attempt: 2
  critic_level: micro
  evaluated_at_utc: 2026-12-19T03:12:00Z
  stg_sha256: "<64-hex sha256 of frozen -stg.md>"
  delta_anchor: "<git commit/diff hash or GIT=NO tree sha256>"
  write_scope_check: PASS
  tier1_oracle_exit: 0
  verdict: PASS
  blocking_findings: []
  uncertified:
    - "Remote SLSA attestation workflow remains UNCERTIFIED: remote_ci_pending until public v1.0.0"
```
````

## 3. Coordinator Sealing Invariant

The Coordinator MUST NOT flip `a.b.c.d-prx.md` to `mutability: sealed` (`status: active`) unless `## Critic Verdict Log` is non-empty, `stg_sha256` is identical across every logged attempt, and the **terminal entry** carries `verdict: PASS` (with `critic_level: macro` required on the terminal `d_max` receipt of a Minor or Patch cycle).

<!-- meta:start -->
```yaml
id: GALDRA-CRITIC-VERDICT-TAXONOMY-SKILL
title: "Verdict Taxonomy & Verdict Log Contract Skill"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-23T19:40:00Z
governed_by:
  - "skills/engagement/critic/read-only-audit/SKILL.md"
  - "docs/axioms-graph/epistemic-layers.md"
  - "docs/axioms-graph/separation-of-powers.md"
status: active
```
<!-- meta:end -->
