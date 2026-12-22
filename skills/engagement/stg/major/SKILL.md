---
name: galdra-engagement-stg-major
description: "Major Protocol Skill (`a.`) — Epoch Constitutions & Breaking Transitions. Activate when: Graduating 0.x -> 1.0.0 or proposing a backward-incompatible epoch transition (a -> a+1) in S(v) or L(v)"
---

# Major Protocol Skill (`a.`) — Epoch Constitutions & Breaking Transitions

> Scope: Plane 2 strategic skill governing Epoch Constitutions (`v<a>/a-stg.md`), `0.x -> 1.0.0` contract graduation, backward-incompatible transitions (`a -> a+1`), economic blast-radius gates, release candidates, and support/EOL policies.

## Skill Binding

```yaml
trigger: "Graduating 0.x -> 1.0.0 or proposing a backward-incompatible epoch transition (a -> a+1) in S(v) or L(v)"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Epoch Constitution Authoring (Space) — evaluate rupture thesis vs. H0, inventory external blast radius, author 1:1 breaking-changes migration map, declare EOL regime, and freeze v<a>/a-stg.md; 0 source-code edits"
exit_gate: "v<a>/a-stg.md frozen (sha256sum) with H0 defeat, 1:1 breaking-changes migration map, EOL policy, RC Tier 2/3 upgrade plan, and explicit human GO before prx/development execution"
```

## 1. Purpose & Ontological Role (Space vs. Time)

A Major (`a.`) is the **Constitution of an Epoch** — it governs *Space* (which contracts, public surfaces, global laws, and compatibility promises remain invariant across the entire epoch), whereas `goals.md` governs *Time* (dynamic sequencing across Minors):

- **Artifact Path:** `stg-prx-graphs/v<a>/a-stg.md` (`node_type: stg`, `layer: estratografia`, `mutability: frozen` upon `GO`).
- **Scope Boundary:** Defines epoch invariants and the founding `a.0` cut. NEVER acts as a weekly backlog or duplicates Minor dossiers.
- **Execution Handoff:** Founding `a.0` implementation steps live in `v<a>/a.0/a.0.0.d-{stg,prx}.md`, executed under `skills/engagement/prx/development/SKILL.md` and audited under `skills/engagement/critic/read-only-audit/SKILL.md`.

## 2. Two Mathematical Regimes of House `a.`

- **Regime I — Contract Graduation ($0.b.c \to 1.0.0$):**
  - During $a = 0$ (Stealth / Lab), global laws $L(v)$ may evolve inside Minors `.b`.
  - Graduating to `1.0.0` does NOT require breaking anything; it is the formal **Contract Freeze** making backward compatibility inviolable across all subsequent `1.b.c` releases.
  - **Minimum Graduation Criteria:** At least 2 consecutive field cycles with zero unplanned churn in Surface $S(v)$, zero `NON-DECIDED` architectural blockers in core contracts, and 1:1 `Docs == Code` parity across `ARCHITECTURE.md` and `spec/`.
- **Regime II — Breaking Epoch ($a.b.c \to (a+1).0.0$, for $a \ge 1$):**
  - Triggered deterministically whenever $v \to v'$ invalidates at least one previously valid consumer of $S(v)$ or $L(v)$:

$$\exists\, x \in \text{Dom}(S(v)) \;\text{ such that }\; \text{Valid}_{v}(x) \;\land\; \neg\text{Compat}_{v'}(x)$$

  - Includes removing or renaming commands, flags, exit codes, JSON keys, persisted directory layouts, or tightening validation on previously accepted inputs.
- **Anti-Vanity & Anti-Smuggling Laws:** NEVER increment `a.` for marketing or feature volume when 100% backward compatibility holds (that is `.b`). Once $a \ge 1$, NEVER smuggle a breaking change inside a `.b` or `.c` release.

## 3. Economic & Strategic Gate (Cost of Rupture)

Every Major imposes a migration tax on downstream scripts, harnesses, and users. A Major MUST clear three gates before freezing `a-stg.md`:

1. **Rupture Thesis vs. Null Hypothesis ($H_0$):** Explicitly defeat $H_0$ (*"evolve additively in `.b` via opt-in flags, new subcommands, or compatibility shims"*), proving that cumulative maintenance, security, or architectural ceiling cost exceeds the one-time migration tax.
2. **Blast Radius Inventory:** Enumerate every external consumer impacted outside the repository — agent harnesses, constitution skills, CI workflows, host scripts, and persisted disk layouts.
3. **Support & EOL Declaration:** Declare the lifecycle of epoch `a` upon promoting `a+1`:
   - **Clean Cut (Zero LTS):** Epoch `a` closes immediately; all future patches target `a+1` only (default for `0.x` and internal toolchains).
   - **Dual Window (`N` and `N-1`):** Epoch `a` stays open strictly for security/critical `.c` backports until a fixed UTC EOL date.

## 4. Transition Engineering & Release Candidate Gate

1. **Expand-and-Contract Deprecation (when $a \ge 1$):** Whenever feasible, the final Minor `a.last` ships the replacement contract with deterministic deprecation warnings prior to removal in `(a+1).0.0`.
2. **1:1 Breaking Changes Ledger & Migration Map:** Pair every breaking change with old behavior, exact replacement, runnable migration recipe/script, and concrete rollback path.
3. **Mandatory Release Candidate (`v(a+1).0.0-rc.N`):** No Major promotes directly to `main` without at least one `rc` passing Tier 2 clean-room closure and Tier 3 live proof, including an explicit upgrade test from `v(a).last` to `v(a+1).0.0-rc.N`.
4. **Surface Diff & Cryptographic Provenance:** Before tagging `v(a+1).0.0` on `main` ($d \to 0$), run an automated surface diff ($S(v)$ vs. $S(v')$) confirming 1:1 `Docs == Code` parity, accompanied by signed tag, `SHA256SUMS`, SPDX SBOM, `SECURITY.md`, and SLSA provenance attestation.

## 5. Canonical Anatomy of `v<a>/a-stg.md` (6 Sections)

1. **Epoch Regime & Target:** Graduation (`0 -> 1`) or Breaking (`a -> a+1`), plus active `main` baseline.
2. **Rupture Thesis & $H_0$ Defeat:** Why additive evolution fails and why the epoch transition pays for itself.
3. **Epoch Constitution ($S(v')$, $L(v')$, Environment):** Frozen surface laws, dependency/runtime invariants, and compatibility promises.
4. **Breaking Changes Ledger & 1:1 Migration Map:** Complete inventory of breaks, replacements, blast radius, and rollback path (or `none` for clean `0 -> 1` graduation).
5. **Support / EOL Policy & RC Verification Plan:** Clean Cut vs. Dual Window, `rc.1` verification criteria, and upgrade test proof.
6. **Promotion Gate:** Exact conditions required to seal `v(a+1).0.0` on `main` and update `stg-prx-graphs/goals.md`.

<!-- meta:start -->
```yaml
id: GALDRA-STG-MAJOR-SKILL
title: "Major Protocol Skill (`a.`) — Epoch Constitutions & Breaking Transitions"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-22T06:34:00Z
governed_by:
  - "skills/engagement/stg/goals/SKILL.md"
  - "docs/axioms-graph/epistemic-layers.md"
  - "docs/axioms-graph/document-substrate.md"
status: active
```
<!-- meta:end -->
