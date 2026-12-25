---
name: engagement-prx-plugin-verification-gates
description: "Governs verification of opt-in five-surface Harness Plugin adapters (rules, skills, agents, <5 ms fail-closed hooks, MCP), enforcing Zero Dead Surface pruning, clean-room zero-residue uninstall, and zero out-of-distribution false positives. Activate when verifying, auditing, or releasing a five-surface Harness Plugin adapter across Tier 1, Tier 2, and Tier 3 gates."
---

# Plugin Verification & Five-Surface Gates Skill

> Scope: Verification skill for opt-in five-surface Harness Plugin adapters (`rules`, `skills`, `agents`, `< 5 ms` fail-closed `hooks`, `MCP`) used under Galdra's fallback contingency (`ARCHITECTURE.md` Section 6), enforcing mechanical parity, zero-residue clean-room lifecycle, and zero OOD false positives.

## Skill Binding

```yaml
trigger: "Verifying, auditing, or releasing an opt-in five-surface Harness Plugin adapter across Tier 1 mechanical, Tier 2 clean-room, and Tier 3 behavioral gates"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Plugin Surface Verifier — validate five-surface parity (rules, skills <= 6, agents, < 5 ms exit-2 fail-closed hooks, MCP), Zero Dead Surface pruning, clean-room zero-residue uninstall, and 0 OOD false positives"
exit_gate: "Tier 1 (< 5 ms fail-closed hooks, SHA256SUMS, 0 4-part SemVer), Tier 2 (0 host residue after uninstall --purge-data), and Tier 3 (Delta T_boot measured, 0 OOD false positives) empirically certified"
```

## 1. Five-Surface Organism & Decoupling Rule

A Harness Plugin adapter is a five-surface organism (`rules`, `skills`, `agents`, `hooks`, `MCP`) — never reduced to an isolated MCP pipe and never allowed to absorb Galdra's pure Go compiler core (`ARCHITECTURE.md` Section 6):

- **Zero Dead Surface Pruning:** Every declared active surface MUST be live, wired, and verified; unused directories, empty stubs, or dormant hook declarations fail audit.
- **Paired `(Guide, Sensor)` Invariant:** Every high-stakes rule in `rules/` or `skills/` MUST pair with a deterministic `< 5 ms` computational gate in `hooks/` (invoking the static `galdra` binary or a zero-dependency script returning `exit 2` on policy denial).
- **Graceful Degradation:** Uninstalling the plugin adapter MUST degrade cleanly back to direct `galdra` CLI + `constitution/` operation with zero broken host state.

## 2. Three-Tier Plugin Verification Gates

1. **Tier 1 — Zero-Token Mechanical Surface Gates:**
   - `activeSurfaces` manifest matches physical files 1:1 with zero dead surfaces.
   - `(Guide, Sensor)` pairing verified deterministically across every blocking rule.
   - Synchronous guard `hooks` execute in `< 5 ms` (p99) and fail closed (`exit 2`, pure JSON `stderr`) on policy, scope, or premature-successor violations.
   - Skill count obeys `<= 6` skills per plugin bundle, `SHA256SUMS` digests match, and `plugin.json` contains **zero** 4-part (`a.b.c.d`) version strings.
2. **Tier 2 — Clean-Room Zero-Residue Lifecycle:**
   - Execute `install -> doctor -> ping -> hooks -> uninstall --purge-data` inside a fresh container (`debian:trixie-slim` or equivalent).
   - Confirm **`0` residual files, symlinks, hook entries, or config mutations** on the host after uninstall.
3. **Tier 3 — Comparative A/B Field & Behavioral Proof (Nemesis Law):**
   - Benchmark `Arm A` (pure CLI + `constitution/`) versus `Arm B` (CLI + plugin adapter) in clean-room field runs.
   - Measure cold-start token and latency delta (`Delta T_boot`) and prove **`0` out-of-distribution (OOD) false-positive intent triggers** under `constitution/engagement/critic/normative-gates/SKILL.md`. Prune any hook or skill that fails to deliver measurable net safety or reliability gain.

## 3. Negative Operational Limits

- **Soft Security Theater Risk:** Shipping a plugin with advisory-only prose hooks (`exit 0` warnings) or slow `> 50 ms` interpreted hook scripts degrades operator throughput without enforcing real boundaries; fail fast in Tier 1.

<!-- meta:start -->
```yaml
id: GALDRA-PRX-PLUGIN-GATES-SKILL
title: "Plugin Verification & Five-Surface Gates Skill"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "skills/engagement/prx/verification-tiers/SKILL.md"
  - "skills/engagement/critic/normative-gates/SKILL.md"
  - "docs/axioms-graph/document-substrate.md"
status: active
```
<!-- meta:end -->
