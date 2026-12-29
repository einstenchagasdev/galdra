# Lovelace 1843 — Pragmatic Algorithm Protocol

> Upward: `computational-math/lovelace/papers-index.md` · Scope: Six-stage pragmatic protocol extracted strictly from Ada Lovelace's signed 1843 Notes A–G, bounded below the over-math-engineering threshold.

## 1. Pragmatic Cutoff Rule

- **Keep:** Explicit failure baseline, non-ambiguous types, tripartite state (`Data`, `Working`, `Result`), fixed variable roles, explicit value lifetimes (`retain` vs. `drop`), minimal symbolic trace (`1` happy path + `1` boundary case), and an external deterministic oracle.
- **Cut:** Avoid heavy theorem-proving ceremony on routine docs, flags, or trivial single-file fixes; escalate to Lean 4 only when state machines, solvers, parsers, or security invariants demand universal guarantees.

## 2. Six-Stage Execution Spine

1. **Problem & Baseline (`Notes A, F, G`):** Separate reusable mechanisms (*Analytical*) from one-off tables (*Difference*), anchor observed failure rates, and verify finite discrete steps.
2. **Rules & Anti-Drift (`Notes A, B, D`):** Ban overloaded control/data fields, place every load-bearing rule in executable gates rather than spectator prose, and require zero-residue cleanup of working state.
3. **Tripartite State (`Notes B, D, G`):** Declare immutable `Data`, transient `Working` registers with fixed offices, and persistent `Result` slots before coding logic.
4. **Processing & Lifetimes (`Notes B, C, D, E, G`):** Decouple operations from operand routing, track versioned updates (`^m V_n`) and last-use drops, bound nested vs. sequential loops, and reuse incremental state (`O(n^2)` over `O(n^3)`).
5. **Output Granularity (`Notes A, E`):** Choose explicitly between opaque scalar aggregates, per-term vectors, or decomposed numeric-symbolic traces.
6. **External Executable Oracle (5 Verified 1843 Defects):** Even Lovelace's paper trace leaked five concrete defects (`Op 4` operand transposition `V5/V4`, `Op 24` recursive sign failure corrupting `B_3` magnitude to `-19/30`, `Op 25` `V11` zero-residue leak across `n >= 2`, `Op 21` SSA index typo `^0 V_12`, and `notegt2` bound typo `n+2`). Every paper specification MUST terminate in a mechanical oracle.

<!-- meta:start -->
```yaml
id: GALDRA-MATH-LOVELACE-PROTOCOL
title: "Lovelace 1843 — Pragmatic Algorithm Protocol"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-28T02:28:00Z
updated_at_utc: 2026-12-28T02:28:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "computational-math/lovelace/papers-index.md"
status: active
```
<!-- meta:end -->
