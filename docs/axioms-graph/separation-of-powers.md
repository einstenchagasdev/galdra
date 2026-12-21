# Separation of Powers & Agentic Governance Axiom

> Scope: Constitutional separation of powers across Strategist, Coordinator, Execution Worker, Read-Only Critic, and Security Auditor roles, enforcing physical privilege isolation, zero self-certification, closed four-verdict routing, and the Law of the Human Sovereign Signatory.

## 1. Five Non-Overlapping Operational Powers

Agentic reliability breaks down whenever a single agent plans a contract, mutates code, and self-certifies its own output inside one polluted context window. Galdra partitions authority into five distinct roles enforced by physical tool boundaries rather than prompt admonitions alone:

- **Strategist (Legislative — `stg`):** Inspects live host and repository state via read-only probes, conducts hypothesis falsification (`H0` defeat and ACH), decomposes work into write-disjoint `.d` waves, and freezes `-stg.md` contracts (`sha256sum`). Holds **zero source-code edit authority** while authoring strategic contracts.
- **Coordinator (Executive Orchestrator — `prx`):** Validates frozen `-stg.md` hashes and DAG disjointness ($W(s_i) \cap W(s_j) = \emptyset$), dispatches bounded Execution Workers, enforces zero-token mechanical locks (`git diff --name-only` or pre/post SHA-256 manifests), executes Out-of-Band verification oracles outside worker control, invokes clean-context Critics, appends verdicts verbatim to `## Critic Verdict Log`, and seals `-prx.md`. Protects its own context window by reading structured verdicts and `file:line + clause` citations rather than raw intermediate loop diffs.
- **Execution Worker / Builder (Bounded Executor — `prx`):** Activated strictly after `-stg.md` freeze. Receives one atomic `.d` slice with pinned `read_scope` and `write_scope` ($W(s_i)$), mutates ONLY files inside $W(s_i)$, runs targeted tests, and returns a compact receipt (`<= 200` tokens). NEVER edits `-stg.md`, `-prx.md`, or `main`, and NEVER expands $W(s_i)$ unilaterally.
- **Read-Only Critic (Judiciary — `critic`):** Instantiated in a **clean context** (`0` inherited Strategist, Coordinator, or Worker dialogue) with **physically zero write tools** and **zero web search access**. Evaluates strictly on a *Blocking-Only* rubric across two levels — **Micro-Critic** (per `.d` step) and **Macro-Critic** (terminal release closure) — verifying `Required Truths -> Existing Artifacts -> Wired Key Links` and emitting one of four closed verdicts (`0` `-crt.md` files).
- **Security Auditor (Periodic Independent Oversight — `sec`, `Critic != Sec`):** Operates periodically at pre-release, trust-boundary deltas ($\Delta\Sigma$), and CVE events rather than on every routine `.d` slice. Audits supply chain, CI/CD permissions, pinned actions, secrets hygiene, and confinement boundaries with **zero code-mutation, shell-deploy, or Git push privileges**.

## 2. Physical Isolation Over Soft Security Theater

- **Zero-Write-Tool Physical Enforcement:** A Read-Only Critic MUST have `write_file`, `edit_file`, patch-apply, and mutating CLI verbs physically removed from its runtime toolset. Prompt instructions asking an agent "not to edit files" while write tools remain attached constitute prohibited *Soft Security Theater*.
- **Out-of-Band Mechanical Verification:** A Worker's self-reported test pass is never sufficient for sealing. The Coordinator MUST execute Tier 1 deterministic oracles (`make verify`, `go test -race`, `scripts/check-invariants.sh`) Out-of-Band (`exit 0`) before spawning the Read-Only Critic — ensuring zero LLM Critic tokens are wasted on code that fails compilation or linting.

## 3. Closed Four-Verdict Routing & Circuit Breakers

Every Read-Only Critic evaluation returns exclusively one of four closed verdicts:

- **`PASS`:** `stg_sha256` intact, $\Delta W \subseteq W(s_i)$, Out-of-Band verification green, unexecuted remote checks honestly logged as `UNCERTIFIED`, and 100% of Goal-Backward truths satisfied. Authorizes Coordinator seal (`mutability: sealed`).
- **`FAIL_SCOPE`:** Unauthorized mutation outside declared `write_scope` ($\Delta W \setminus W(s_i) \neq \emptyset$). Coordinator immediately reverts unauthorized paths, logs `FAIL_SCOPE` in `## Critic Verdict Log`, and halts silent scope expansion.
- **`FAIL_IMPL`:** Spec intact and scope respected, but blocking code, negative-test, or anatomy defect present. Permits bounded local retry (`attempt <= 3`), with **mandatory anti-loop circuit-breaker escalation at `attempt: 2`** whenever the same broken invariant repeats or exhibits zero semantic progress.
- **`FAIL_SPEC`:** Frozen `-stg.md` contradicts disk reality or upstream constitutional invariants. Triggers an immediate **Hard Halt** (`0` worker retries, `0` Coordinator improvisation) for Strategist supersession.

## 4. Law of the Human Sovereign Signatory

- **High-Signal Escalation Only:** Autonomous execution loops interrupt the human operator strictly on four conditions: full **`PASS`** ready for sign-off/release, **`FAIL_SPEC`** contract contradiction, **`FAIL_SCOPE`** boundary breach, or **`CIRCUIT_BREAKER`** stall at `attempt: 2`.
- **External Transmission Air-Gap:** No autonomous agent MAY open upstream open-source pull requests, post public issue comments, push signed public release tags, or publish external advisories without explicit **Human Sovereign Signatory** line-by-line review and authorization.

<!-- meta:start -->
```yaml
id: GALDRA-AXIOM-SEPARATION-OF-POWERS
title: "Separation of Powers & Agentic Governance Axiom"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "constitution/axioms/epistemic-layers.md"
  - "constitution/axioms/meta-engineering.md"
status: active
```
<!-- meta:end -->
