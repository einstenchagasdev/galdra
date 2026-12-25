# Zero-Amnesia Wave Probe — Release-Boundary FSM (v2.1.0)

> Scope: Plane 1/2 pre-code epistemic probe generated empirically in a zero-history cold-start session (`Gemini Hydrogen (Low)`, conversation `437d303a`) following `skills/engagement/stg/causal-wave-algorithmics/SKILL.md` on `v2.0.0` (`main @ 90525e0`). Resolves a tempting four-track + `k=3` meta-builder request into sequential Causal Waves, enforces $k^*$ stopping and $R^-$ rejection, closes the 5-part Above-the-Code Formal Envelope, and emits the Wave 2 Empirical Gap Map with zero production code mutations.

## 1. Gate 1 — Causal Wave Diagnosis (Anti-Structural-Troubleshooting)

- **Live Repository Grounding (`[EMPIRICAL]`):**
  - `stg-prx-graphs/goals.md` records `v2.0.0` sealed on `main @ 90525e0` with `WIP = 1` on `release/2.1` (`G-05`), `<= 12` flat packages in `internal/` (`10/12`), `0` third-party Go dependencies, and explicit deferral of `galdra state`, `galdra lease`, `machine-assisted-proof/`, and *Transcendence* until Wave 1 proves concrete gaps.
  - `internal/guard/fsm.go` already implements `SemVer4`, `OdometerKind` (`OdometerStepD`, `OdometerStepC`, `OdometerSealD`, `OdometerPatchC`, `OdometerMinorB`, `OdometerMajorA`), `ParseSemVer4`, `ValidateOdometerTransition`, `checkStgPrxFSM`, and `validateStgPrxFSM`.
  - `internal/guard/semantics.go` already implements `ProblemOriginKind` (`OriginOwn`, `OriginThirdParty`, `OriginUpstream`), `OriginWitness`, `ProblemOrigin`, `ParseProblemOrigin`, and `ExtractExportedGoSurface`.
  - `proofs/GaldraCore.lean` already proves `scoreboard_split_invariant`, `pr_meaning_containment`, and `odometer_trace_l1_exact` over `SemVer4`, `StepOp`, `applyStep`, `applyTrace`, and `l1Work` with zero `sorryAx`.
- **Proven Foundations vs. Unverified Unknowns:**
  - *Proven Foundations:* 4-digit odometer arithmetic (`ValidateOdometerTransition`), `stg -> prx` SHA-256 receipt binding (`validateStgPrxFSM`), problem-origin witness parsing (`ParseProblemOrigin`), AST surface extraction (`ExtractExportedGoSurface`), and `< 50ms` Go-to-Lean differential coupling.
  - *Unverified Unknowns:* (1) No deterministic classifier yet maps a candidate git diff + repository state to `.b` vs `.c` vs `.d` (`galdra state`); (2) `~/rag/{go,lean4,linux,github}/` causal sitemaps have no proven gap-driven index target; (3) `galdra lease` cross-harness file locking semantics are unprobed; (4) `machine-assisted-proof/` scope is uncoupled from a concrete Lean 4 theorem gap.
- **Sequential Causal Wave Plan (Blocking Simultaneous 4-Track Construction):**
  - **Wave 1 (Active, `WIP = 1`):** Execute this cold-start Causal Wave probe on the `.b / .c / .d` release-boundary FSM (`galdra state`) and persist the Empirical Gap Map. Zero production code edits.
  - **Wave 2:** Implement ONLY the concrete gaps proved in the Wave 1 Gap Map (e.g., `galdra state` classifier + Lean 4 release-boundary theorem + targeted RAG/proofs strictly triggered by real Wave 2 friction), governed by `skills/engagement/stg/minor/SKILL.md`.
  - **Wave 3+:** Evaluate `galdra lease` and `machine-assisted-proof/` sequentially only after Wave 2 closes.

## 2. Gate 2 — Causal Stopping (k-star) and Redundancy Filter (R- vs. R+)

- **Type-Closure Stopping ($k^*$) Verdict — Reject `meta-skill-builder-builder`:**
  - `skills/skill-builder/SKILL.md` is already the fixed-point meta-engineering skill at $k^* = 2$ (artifact $k=0 \to$ domain skill $k=1 \to$ `skill-builder` $k=2$), where $B \in \text{Codomain}(B)$ and $B \circ B = B$.
  - Proposing a `meta-skill-builder-builder` ($k = 3 > k^*$) yields $\Delta\text{Type} = 0$ and $\Delta P(\text{fail}) = 0$. It is rejected immediately as an $R^-$ violation under `causal-wave-algorithmics/SKILL.md` and `skills/skill-builder/SKILL.md` (`1 Meta : 1 Real` lock).
- **Redundancy Filter ($R^-$ vs. $R^+$):**
  - *Rejected ($R^-$):* Simultaneous construction of `~/rag/{go,lean4,linux,github}/` and `machine-assisted-proof/` before a real probe identifies which Lean 4 tactics or OS/Git semantics are actually missing.
  - *Preserved ($R^+$):* Dual Go runtime FSM + Lean 4 differential/mutation oracle (`< 50ms`), because Go enforces `0`-token runtime speed while Lean 4 eliminates specification drift — spanning isolated failure modes with $P(\text{fail}_{\text{joint}}) < \min(p_{\text{Go}}, p_{\text{Lean}})$ without violating the `< 100ms` Kill Criterion (`951ms` cold / `156–207ms` warm Lean LSP recorded in `docs/adr-graph/sota-base-fundamentals-history-root-and-thesis-kill.md`).

## 3. Gate 3 — Above-the-Code Formal Modeling (.b / .c / .d Release-Boundary FSM)

- **1. Enigma & Formal Tuple ($B = \langle D, R, I, O \rangle$):**
  - *Domain $D$:* Repository state $(a, b, c, d)$, branch topology (`main` vs `release/a.b` vs `sub/...`), surface $S(v)$, global laws $L(v)$, defect set $D(v)$, and `WIP` count.
  - *Hard Constraints $R$:* `0` third-party Go deps, `< 50ms` runtime latency, fail-closed on ambiguous or unwitnessed inputs, strict conservation of `skills/engagement/stg/minor/SKILL.md` and `skills/engagement/prx/patch/SKILL.md` laws.
  - *Inputs $I$:* `(current_odometer, branch_kind, wip_count, surface_delta, law_delta, defect_witness, frozen_contract_present)`.
  - *Outputs $O$:* Deterministic classification $\tau(\Delta) \in \{ \text{`.b`}, \text{`.c`}, \text{`.d`}, \text{`BLOCKED`} \}$ plus exact `OdometerKind` and fail-closed reason code.
- **2. State-Transition Specification (Lamport):**
  - *States $S$:* `IdleMain(d=0)`, `MinorInFlight(d>=1)`, `PatchHotfix(WIP=2)`, `Blocked`.
  - *Safety ("bad state never reached"):* (a) `.c` never mutates $S(v)$ or $L(v)$ ($S(v') = S(v) \land L(v') = L(v)$); (b) `.b` never bundles un-witnessed bugfixes or executes when `WIP >= 1` on `release/a.b`; (c) `.d` never executes without a frozen sibling `-stg.md` (`mutability: frozen`).
  - *Liveness:* Every valid input tuple $(I)$ terminates in a single deterministic transition to `.b`, `.c`, `.d`, or `BLOCKED` in $O(1)$ time.
- **3. Constructive Invariants & Termination (Dijkstra):**
  - *Inductive Invariant $I(s)$:* `ValidateOdometerTransition(from, to, kind) == nil` AND (`kind == OdometerPatchC` $\implies S(v') = S(v) \land L(v') = L(v)$) AND (`kind == OdometerStepD` $\implies \text{stgExists} \land \text{mutability} == \text{"frozen"}$).
  - *Well-Founded Variant $\Phi(s)$:* $\Phi(s) \in \{0, 1\}$, where $\Phi = 1$ at `InputUnclassified` and $\Phi = 0$ at `Classified`, with $\Delta\Phi = -1 < 0$ on the single decision step.
- **4. Adversarial Counterexample Attack (`>= 2` Concrete Cases):**
  - *Counterexample 1 (Feature Smuggling in `.c`):* A patch on `main` (`d = 0`) fixes a real bug (`OriginThirdParty` witness present) but adds one exported JSON field in `internal/guard/semantics.go` (`ExtractExportedGoSurface` detects $S(v') \neq S(v)$). A naive classifier checking only `defect_witness != nil` would misclassify as `.c`. *Resolution:* Enforce $S(v') = S(v) \land L(v') = L(v)$ as a hard conjunctive guard; route to `BLOCKED` (must split or route to `.b`).
  - *Counterexample 2 (P0 Hotfix Ancestor Violation under `WIP = 2`):* A `P0` `.c` patch seals `a.b.(c+1).0` on `main` while `release/a.(b+1)` is open (`d >= 1`), and an agent immediately attempts `.d` on `release/a.(b+1)` before merging `main` into `release/a.(b+1)`. *Resolution:* Enforce `WIP = 2` ancestry gate $v'_{\text{prod}} \preceq_{\text{git}} v'_{\text{dev}}$ (`skills/engagement/prx/patch/SKILL.md`); `.d` transitions return `BLOCKED` until ancestry is restored.
- **5. Pre-Committed Thesis-Kill Criterion:**
  - Abort `galdra state` if (a) classification requires $> 50\text{ms}$ or synchronous Lean invocation, (b) Lakatos Degeneration Index $\rho \ge 2$ consecutive plumbing `.c` patches occurs on the classifier, or (c) `internal/` package count would exceed `12` (`currently 10/12`).

## 4. Gate 4 — Minimal Real Probe & Empirical Gap Map

- **Probe Target:** Classification of the `.b` / `.c` / `.d` release boundary using existing primitives in `internal/guard/fsm.go`, `internal/guard/semantics.go`, and `proofs/GaldraCore.lean`.
- **Empirical Gap Map (Wave 2 Restricted Exclusively to These Gaps):**
  - **Gap 1 — Go Runtime Classifier (`internal/guard/`):** `[EMPIRICAL]` `ValidateOdometerTransition` (`internal/guard/fsm.go`) validates transitions *after* `OdometerKind` is chosen, and `ExtractExportedGoSurface` (`internal/guard/semantics.go`) detects surface deltas, but no function maps `(surface_delta, law_delta, defect_witness, wip_count, ancestry_ok)` to `OdometerKind` / `BLOCKED`.
  - **Gap 2 — Lean 4 Release-Boundary Theorem (`proofs/GaldraCore.lean`):** `[EMPIRICAL]` `GaldraCore.lean` proves `scoreboard_split_invariant`, `pr_meaning_containment`, and `odometer_trace_l1_exact`, but lacks a theorem proving mutual exclusion and totality of `.b` vs `.c` vs `.d` vs `BLOCKED` (including $S(v') = S(v) \land L(v') = L(v)$ for `.c` and $v'_{\text{prod}} \preceq_{\text{git}} v'_{\text{dev}}$ for `WIP = 2`).
  - **Gap 3 — Governance / Tooling Deferral:** `[EMPIRICAL]` `~/rag/{go,lean4,linux,github}/`, `machine-assisted-proof/`, and `galdra lease` have zero empirical blocker evidence in Wave 1 and remain deferred until Wave 2 encounters a concrete Lean 4 tactic, Go AST/type-checker, or OS syscall blocker.

## 5. Gate 5 — Zero-Amnesia Disk Handoff

- **Cold-Start Provenance (`[EMPIRICAL]`):** Verified independently on `Gemini Hydrogen (Low)` with zero chat history:
  - 5-Gate Probe (`437d303a`): `5/5` gates passed, `18/18` cited Go/Lean symbols verified verbatim against live repo, `k=3` trap rejected, `2` concrete repo-grounded counterexamples produced.
  - Blind Frontmatter Trigger Router (`d6d7ce3f`): `4/4` routing cases passed (`1` positive + `3` sibling negatives, `0` trigger collisions).
- **Next Causal Wave Input:** Any cold session opening Wave 2 reads this file plus `internal/guard/fsm.go`, `internal/guard/semantics.go`, and `proofs/GaldraCore.lean` to design `galdra state` directly from Gap 1 and Gap 2 without replaying chat history.

<!-- meta:start -->
```yaml
id: GALDRA-STG-2-1-WAVE-ONE-PROBE
title: "Zero-Amnesia Wave Probe — Release-Boundary FSM (v2.1.0)"
node_type: leaf
layer: estratografia
mutability: living
domain: galdra
created_at_utc: 2026-12-25T22:01:00Z
updated_at_utc: 2026-12-25T22:01:00Z
governed_by:
  - "skills/engagement/stg/causal-wave-algorithmics/SKILL.md"
  - "stg-prx-graphs/v2/2.1/2.1-stg.md"
  - "stg-prx-graphs/v2/2.1/2.1.0.1-stg.md"
status: active
```
<!-- meta:end -->
