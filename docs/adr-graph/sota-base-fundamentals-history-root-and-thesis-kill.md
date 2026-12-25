# SOTA as Base, Fundamentals and History as Root, and In-Flight Thesis-Kill Protocol

> Upward: `ARCHITECTURE.md` · Scope: meta-epistemic governance law for Galdra v2.0.0 defining the lineage principle ("SOTA as the base, fundamentals and history as the root"), radical minimalism via deletion, and deterministic in-flight falsification triggers that stop degenerating implementation theses before sunk cost accumulates.

Date: 2026-12-25 | Status: Accepted

## 1. Y-Statement Executive Summary

In the context of advancing Galdra into Epoch `v2.0.0` toward formal-semantic verification (*Transcendence*), facing the structural blind spot where internal proofs (Lean 4) and local tests (CI/Docker) can both report green while an architectural thesis accumulates disconnected code, decorative tautologies, and boiling-frog monoliths, we will adopt **the Lineage Principle ("SOTA as the base, fundamentals and history as the root") paired with Radical Minimalism and an In-Flight Thesis-Kill Protocol** and neglect both unexamined SOTA mimicry ($H_0$) and purely speculative first-principles reinvention, to detect and halt degenerating implementation theses mid-flight while shrinking total system surface, accepting mandatory falsifying spikes and ruthless deletion of uncoupled artifacts.

## 2. Context & Drivers

- `[OBSERVED]` A read-only forensic audit of `main @ 06a2202` revealed that despite `21/21` Lean 4 theorems, `8/8` CI stages, and `37/37` Docker checks passing, `18/21` Lean theorems were definitional tautologies with zero differential link to Go, `11` exported guard/FSM/semantics functions had zero production callers (`internal/guard/flow_fsm.go` 4/4 unwired; `internal/guard/semantics.go` 3/4 unwired), `internal/cli/cli.go` grew to `1,712` LOC through incremental additions, and a legacy `33.5 KB` Python hook coexisted beside the native Go hook.
- `[OBSERVED]` A live falsifying latency spike on Lean 4.37.1 (Linux x86_64 verification host) measured `951ms` cold CLI checking and `156–207ms` warm `lean --server` LSP edits (`PASS` and negative-control `FAIL`), proving empirically before coding that synchronous runtime Lean checking cannot satisfy a `< 100ms` hot loop and must pivot to compiled Go verified by `< 50ms` differential oracles.
- `[OBSERVED]` Philosophy of science and engineering history provide concrete anti-self-deception mechanisms: Imre Lakatos's distinction between progressive and degenerating research programmes (1970), Karl Popper's falsifiability and T.C. Chamberlin's method of multiple working hypotheses (1890), Abraham Wald's optimal stopping, Steve Jobs's radical minimalism, and Elon Musk's first-principles deletion law (delete requirements and components until `>= 10%` must be restored).
- **Ranked Drivers:** (1) Detect wrong or degenerating implementation theses *during* execution rather than post-mortem; (2) Anchor every new abstraction in verified SOTA practice grounded in historical and mathematical fundamentals; (3) Enforce net simplification through deliberate deletion rather than additive bloat.
- **Decision Class:** `type_1_irreversible` (foundational Epoch `v2.0.0` governance law).
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`).

## 3. Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Rely Solely on Green Unit Tests, CI, and Standalone Formal Proofs):**
  - *Good, because* existing CI and Lean gates require no extra meta-level review.
  - *Bad, because* Lean proves only internal consistency ($P \implies Q$) and unit tests prove only local isolation, failing to catch unwired modules, tautological theorems, or incremental monolith growth. Defeated by the live `06a2202` audit evidence.
- **Option 1 (Pure First-Principles Reinvention Ignoring Industrial SOTA):**
  - *Good, because* it maximizes conceptual purity free of legacy idioms.
  - *Bad, because* discarding verified SOTA substrates (Go toolchain, Git DAG, Lean 4 kernel, TigerStyle, Google Tricorder ratchets, SLSA) wastes cycles rediscovering solved failure modes.
- **Option 2 (Chosen — SOTA as Base, Fundamentals & History as Root + In-Flight Thesis-Kill Protocol + Radical Deletion):**
  - *Good, because* it grounds every engineering mechanism in four measurable in-flight kill sensors: (1) **Lakatos Degeneration Index** ($\rho$: `>= 2` consecutive plumbing `.c` patches on the same mechanism triggers mandatory `THESIS_DEGENERATING_STOP`); (2) **Live Reachability & Differential Coupling** (zero exported functions without a live path from `cmd/galdra`, zero formal theorems without Go differential/mutation coupling); (3) **Pre-Committed Kill Criteria** across rival hypotheses ($H_1$ vs. $H_2$) declared prior to coding; and (4) **Wald `< 10`-Minute Falsifying Spike** executed before architectural commitment, paired with Jobs/Musk radical deletion (`>= 10%` complexity pruning).
  - *Bad, because* it forces immediate abandonment or refactoring of code that already passed unit tests when reachability, latency, or simplicity gates fail.

## 4. Decision Outcome & Optional Topological Delta

We will adopt **the Lineage Principle ("SOTA as the base, fundamentals and history as the root"), Radical Minimalism via Deletion, and the four-sensor In-Flight Thesis-Kill Protocol** as the supreme meta-engineering constitution for Galdra Epoch `v2.0.0`. The tie-breaking driver is preventing sunk-cost commitment to disconnected or degenerating theses before they calcify into permanent technical debt.

```text
Thesis Intake (H1 vs H2 + 3 Pre-Committed Kill Criteria)
  |
  v  Wald <10m Falsifying Spike (measure hardest assumption first)
  +--[Kill triggered]--> Pivot architecture immediately (0 sunk cost)
  |
  v  Implementation under Jobs/Musk Radical Minimalism (delete >=10% dead mass)
  +--[Lakatos >=2 consecutive plumbing patches]--> THESIS_DEGENERATING_STOP
  +--[0 live callers OR 0 differential/mutation bridge]--> REJECT (dead theater)
  |
  v  Verified Progressive Advancement (simpler surface + stronger invariant)
```

## 5. Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates "mathematical theater" (unwired code and tautological proofs); turns SOTA tools into an empirical floor while using mathematical/historical fundamentals to transcend SOTA limits; catches wrong architectural bets in minutes rather than weeks.
- **Negative Limits:** Introduces upfront friction to define rival hypotheses and kill criteria before coding; ruthless deletion requires breaking backward compatibility for retired legacy scripts (handled explicitly through Major Epoch `v2.0.0` migration mapping).
- **Security Surface Delta:** `Positive Hardening (Attack Surface Contraction)`. Deleting retired Python shims and dead exported functions shrinks Galdra's Trusted Computing Base (TCB) and eliminates unmaintained code paths.

## 6. Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Enforced mechanically via `galdra audit` (4-zone + `<= 12` flat package ceiling), `galdra dag check` (monotonic total file-size ratchet + live wired `semantics.go` guards), Go-to-Lean differential & mutation tests in `go test -race`, and Clean-Context Read-Only Critic auditing of Kill Criteria in frozen `-stg.md` contracts.
- **Reversal Path:** Supersede this ADR via signed PR in a subsequent Major epoch and relax reachability/ratchet gates in `internal/guard/bounds.go` and `internal/substrate/topology.go`.
- **Review Trigger:** Re-evaluate if pre-committed Kill Criteria generate `> 20%` false thesis aborts across `>= 10` consecutive spikes or fail to catch a major unwired subsystem before merge.

## 7. Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Contracts:** `stg-prx-graphs/v2/2-stg.md`, `stg-prx-graphs/goals.md`, `research/README.md`
- **Sibling ADRs:** Complements `docs/adr-graph/algorithmic-epistemology-uncertainty-to-verifiable-proof.md`, `docs/adr-graph/0003-anti-code-vulgarization-and-pragmatic-math.md`, and `docs/adr-graph/mathematical-sterilization-and-zero-trust-kernel.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-SOTA-BASE-ROOT-THESIS-KILL
title: "SOTA as Base, Fundamentals and History as Root, and In-Flight Thesis-Kill Protocol"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-25T18:25:00Z
updated_at_utc: 2026-12-25T18:25:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/meta-engineering.md"
  - "docs/axioms-graph/epistemic-layers.md"
status: active
```
<!-- meta:end -->
