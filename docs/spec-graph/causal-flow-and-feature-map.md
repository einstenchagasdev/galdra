# Causal Flow & Feature Map Specification

> Upward: `ARCHITECTURE.md` · Scope: canonical visual-structural reference for (a) the downward causal execution spine with lateral fail-closed fallback edges and (b) the complete Galdra feature map, formatted strictly within `<= 50` visual columns per diagram line for zero-wrap rendering on narrow Termux portrait viewports.

## 1. Viewport Width & Diagram Rendering Contract

- **Hard Visual Width Ceiling:** Every line inside the Unicode box-drawing diagrams below MUST remain strictly `<= 50` visual characters wide so narrow mobile terminals (e.g., Termux portrait) render the entire causal spine and feature hierarchy with zero line-wrapping corruption.
- **Canonical Glyph Alphabet:** Diagrams use exclusively `│`, `├`, `└`, `─`, `▼`, `▸`, `◆`, and `○` to distinguish vertical causal progression, lateral fail-closed fallback branches, decision gates, and leaf capabilities.
- **Zero-Table Invariant:** All explanatory prose in this specification uses structured lists and narrative paragraphs; Markdown tables are strictly forbidden.

## 2. Downward Causal Flow Spine & Lateral Fallbacks

Before opening a release wave, work follows the directional **M/C/O Refinement Spine** (`docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md` and `docs/adr-graph/heuristic-compression-and-mature-proof-criterion.md`): operational friction supplies basal data (`[O]`), isolated Mathematical Waves build and heuristically compress a Ground Model (`[M]`, `V=1` and `K>>1`), Computational Waves refine `M0 -> M1` in Go (`[C]`), and Operational Waves package hooks, CLI, and skills (`[O]`).

```text
○ [O] Field Friction / Basal Data (calm, 0 rush)
▼
◆ [M] Pure Math Wave (quarantined: 0 CLI/UX)
│ ├─▸ [FALLBACK] basal_data == 0 -> halt Wave M
│ └─▸ [FALLBACK] V=1, K~1 -> Heuristic Compress
▼
○ [C] Computational Wave (Go M0->M1, -race)
▼
○ [O] Operational Wave (hooks, CLI, skills, UX)
```

Atomic problem intake and backlog pruning precede `/meta-plan` (`docs/adr-graph/issue-arena-and-routing.md`, `skills/delivery/issue/SKILL.md`): raw sparks enter frictionlessly via `--draft`, GitHub promotion enforces the scale-invariant 4-tuple $(W, R, A(x), \mathcal{O}(x)) + \text{Veto}(H_0)$ with explicit `Target Repo != Subject` routing (`-R owner/repo`), and `/issue triage` prunes backlog $Q$ before macro room refraction:

```text
○ [/issue --draft] Fast Local Capture (<3s, 0 IO)
▼
◆ [/issue] 5-Step Pre-Flight + (W,R,A(x),O(x))
│ ├─▸ [FALLBACK] Target != Pinned -> Halt/Confirm
│ └─▸ [FALLBACK] H0 Wins -> Veto / Close
▼
○ [/issue triage] Partition Q -> Feed /meta-plan
```

Prior to an explicit legal FDE mandate (`docs/adr-graph/chameleon-fde-lifecycle.md`), external open-source and cold brownfield entry runs strictly under `/chameleon` (`skills/engagement/prx/chameleon/SKILL.md`), enforcing host-native CI/abstraction conformance over air-gapped Output B workspaces and ruin-bounded PCC trust progression until an explicit `ATO` gate unlocks `/singularity` (Regime I `2x`–`10x` clean exit vs. Regime II independent headless runtime):

```text
○ [/chameleon] Host CI + Abstraction Lock (B)
│ ├─▸ [FALLBACK] Foreign Drift -> Strip/Conform
│ └─▸ [FALLBACK] Spam/Desperation -> V_ruin = 0
▼
○ [Output B] Air-Gap rec/hrc + Surgical PRs
▼
◆ [Legal Gate] Explicit Contract / ATO Signed
│ └─▸ [FALLBACK] No Mandate -> Hold Phase 0
▼
○ [/singularity] Regime I (2x-10x) | Regime II
```

For brownfield FDE and sterilization engagements (`docs/adr-graph/singularity-fde-order.md`), macro refraction enters through `/meta-plan` (`skills/engagement/stg/meta-plan/SKILL.md`), freezes untouched counterfactual control $A(x)$ on $(x_{\text{dev}}, x_{\text{holdout}})$ over four orthogonal efficiency axes ($C_{\text{struct}}, C_{\text{exec}}, Q_{\text{deliv}}, V_{\text{flow}}$ under boolean $V_{\text{core}}$), and sequences three intentions with distinct quantitative rulers:

```text
○ [/meta-plan] Type Rooms (9-tuple DAG, 0 diffs)
▼
○ [Anchor] W/R V_core + Freeze Pure A(x) (dev+ho)
▼
○ [Delta-] Subtract + Suture (dC_struct < 0)
│ └─▸ [FALLBACK] UNRESOLVED -> DSM coupled slice
▼
○ [Delta<->] Semantic Refine (C_exec- or Q+)
│ └─▸ [FALLBACK] SATURATED_OP -> seal & advance
▼
◆ [Delta+] Event Horizon (/singularity, r>=rmin)
│ └─▸ [FALLBACK] r < r_min (N <= 3) -> dev loop
```

Inside any wave, the primary execution spine flows monotonically downward from frozen contract compilation (`stg`) through bounded implementation (`dev`), clean-context review (`critic`), independent security audit (`sec`), continuous intermediate CI, human PR review (`pr short/review`), two-boundary sovereign authorization (`galdra hook pre-tool-use`), and atomic CAS promotion to canonical `main`. Every anti-happy-path fault diverts deterministically onto a lateral `[FALLBACK]` edge without mutating protected `main`.

```text
○ [stg] Freeze -stg.md (SHA-256 + write_scope)
│ ├─▸ [FALLBACK] err_origin_unwitnessed
│ │   └─ Reject unparsed third_party/upstream
│ └─▸ [FALLBACK] err_hook_install_invalid
│     └─ Repair hooks before any mutation
▼
○ [dev] Bounded .c/.d slice on sub/* branch
│ ├─▸ [FALLBACK] err_semantic_drift
│ │   └─ Revert .c AST drift or scope escape
│ └─▸ [FALLBACK] Stop: PM-blind / no [FORMAL]
│     └─ Block turn close; cite live oracle
▼
◆ [critic] Clean-context Read-Only Audit
│ ├─▸ [FALLBACK] FAIL_SCOPE
│ │   └─ Halt slice; refract back to [stg]
│ └─▸ [FALLBACK] FAIL_IMPL (N <= 3)
│     └─ Return to [dev] with Verdict Log
▼
◆ [sec] Independent DeltaSigma Trust Audit
│ └─▸ [FALLBACK] err_opsec_leak
│     └─ Scrub secrets/PII; block branch push
▼
○ [ci] Continuous Intermediate CI (release/*)
│ └─▸ [FALLBACK] Tier-1/Tier-2 Red
│     └─ Keep PR uncertified; patch on branch
▼
○ [pr] galdra pr short / galdra pr review
│ └─▸ [FALLBACK] err_stale_base (CAS drift)
│     └─ Rebase on main; re-run [ci] green
▼
◆ [sovereign] Two-Boundary PreToolUse Key Gate
│ ├─▸ [FALLBACK] err_sovereign_key_required
│ │   └─ Fail closed (0 defaults, single-use)
│ └─▸ [FALLBACK] Denied / Pending
│     └─ Capture in PENDENCES.md or hold PR
▼
○ [main] Atomic O(1) CAS Promotion & Seal
```

## 3. Complete Galdra Feature Map

The hierarchy below enumerates all five canonical Galdra capability domains—Core CLI, Guards & Formal Proofs, PR Engine, Native Hook Kernel, and Off-Git OPSEC & Critical Mobile Sync—mapping each surface to its concrete operational responsibility.

```text
◆ GALDRA FEATURE MAP
│
├─▸ Core CLI (cmd/galdra, internal/cli)
│   ├── init / audit / ci (Local == CI parity)
│   ├── dag check / graph (immutability + DAG)
│   ├── help --json (tri-state exit 0/1/2)
│   └── update --check|--apply (SHA-256)
│
├─▸ Guards & Formal Proofs (guard/, proofs/)
│   ├── Backmatter & 4-zone substrate audit
│   ├── Skill Line-1 YAML frontmatter guard
│   ├── FlowFSM (Q0..Q7) & .c/.d op purity
│   ├── Semantic Conservation (AST/Origin/CAS)
│   └── Lean 4.37.1 proofs (0 Mathlib/sorryAx)
│
├─▸ PR Engine (internal/pr)
│   ├── pr preview (<=52-col tree + cards)
│   ├── pr review (bimodal <=5L vs >5L diff)
│   ├── pr short (executive delta summary)
│   ├── pr scoreboard (ProblemID dedup count)
│   └── adopter (zero-DB numbered ledger)
│
├─▸ Native Hook Kernel (internal/hook)
│   ├── pre-invocation (odometer + skill gate)
│   ├── pre-tool-use (2-boundary sovereign key)
│   ├── stop (PM-blind + [FORMAL] proof gate)
│   ├── sec-surfaces (DeltaSigma + OPSEC scan)
│   └── doctor (hook install & parity check)
│
└─▸ Off-Git OPSEC & Critical Mobile Sync
    ├── Day-1 OPSEC scrubber (zero PII/IPs)
    ├── Off-git secret & profile isolation
    ├── Secondary harness test profile guard
    └── Critical mobile sync (err_sync_drift)
```

## 4. Verification & Parity Obligations

- **Width Invariant Check:** Automated checks verifying this specification MUST assert that every line inside fenced `text` code blocks has a visual rune length `<= 50`.
- **Causal Parity Check:** Every fallback reason token cited in the primary execution spine diagram (`err_origin_unwitnessed`, `err_hook_install_invalid`, `err_semantic_drift`, `err_opsec_leak`, `err_stale_base`, `err_sovereign_key_required`) and sync token in the feature map diagram (`err_sync_drift`) MUST remain registered in `internal/diag/diag.go` and validated by `TestFrozenReasonCatalog`.

<!-- meta:start -->
```yaml
id: GALDRA-SPEC-CAUSAL-FLOW-AND-FEATURE-MAP
title: "Causal Flow & Feature Map Specification"
node_type: spec
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-25T03:35:00Z
updated_at_utc: 2026-12-28T00:55:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/spec-graph/cli-and-errors.md"
  - "docs/adr-graph/intermediate-branch-ci-flow-fsm-and-isolated-test-profiles.md"
  - "docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md"
  - "docs/adr-graph/heuristic-compression-and-mature-proof-criterion.md"
  - "docs/adr-graph/singularity-fde-order.md"
  - "docs/adr-graph/chameleon-fde-lifecycle.md"
  - "docs/adr-graph/issue-arena-and-routing.md"
status: active
```
<!-- meta:end -->
