---
name: engagement-critic-read-only-audit
description: "Read-Only Audit & Goal-Backward Verification Skill. Activate when: Spawning a clean-context Read-Only Critic after Out-of-Band Tier 1 (.d Micro-Critic) or Out-of-Band Tier 2 (terminal release Macro-Critic)"
---

# Read-Only Audit & Goal-Backward Verification Skill

> Scope: Judiciary audit skill governing physical `0`-write-tool privilege isolation, clean-context epistemic independence, Two-Level Critic scope (*Micro-Critic* + *Macro-Critic*), the *Blocking-Only* rubric, remote CI/CD `UNCERTIFIED` honesty verification, and three-stage Goal-Backward Audit (`Required Truths -> Existing Artifacts -> Wired Key Links`).

## Skill Binding

```yaml
trigger: "Spawning a clean-context Read-Only Critic after Out-of-Band Tier 1 (.d Micro-Critic) or Out-of-Band Tier 2 (terminal release Macro-Critic)"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Clean-Context Read-Only Critic — physically stripped of all write/edit/mutation tools and web search (0 write tools); evaluates strictly Blocking-Only invariants across frozen -stg.md, verified diff or SHA-256 manifest delta, and Out-of-Band Tier 1–2 logs"
exit_gate: "All Required Truths, Existing Artifacts, and Wired Key Links verified backward against the frozen contract with 0 scope breaches, 0 cosmetic nitpicks, and 0 falsified UNCERTIFIED claims"
```

## 1. Physical `0`-Write-Tool Isolation & Two-Level Critic Architecture

Independent verification fails whenever an evaluator inherits generator reasoning history, retains write tools to quietly patch defects, or conflates step-level checks with release-wide integration:

1. **Zero Mutation Surface (`0` Write Tools & `0` Web Search):** The Read-Only Critic runtime profile physically strips `write_file`, `edit_file`, patch-apply, and mutating CLI commands. Relying solely on prompt admonitions while leaving mutation tools attached is prohibited (*Soft Security Theater*). Any write attempt MUST fail closed at the harness boundary.
2. **Clean-Context Instantiation (`0` Transcript Bleed):** Every Critic invocation starts in a fresh context carrying zero Strategist, Coordinator, or Worker chat history, judging strictly empirical disk artifacts, Git diffs (or `GIT=NO` SHA-256 manifests), and Out-of-Band oracle logs.
3. **Two-Level Critic Scope (*Micro-Critic* vs. *Macro-Critic*):**
   - **Level 1 — *Micro-Critic* (Per-Step `.d` Gate):** Audits one atomic `a.b.c.d` step against its frozen `a.b.c.d-stg.md` `sha256sum`, write-scope containment $\Delta W \subseteq W(s_i)$, and Out-of-Band `Verification Tier 1` (`exit 0`).
   - **Level 2 — *Macro-Critic* (Terminal Release Closure Gate, $d_{\max} \to 0$):** Audits the cumulative integrated `release/a.b` (or `.c` patch; combined into one pass for $k = 1$ Single-Atom Patches) against the parent `a-stg.md` / `a.b-stg.md` / `a.b.c-stg.md` contract, cross-step wiring, 1:1 `Docs == Code` parity, surface diff $S(v) \to S(v')$, negative 4-part public SemVer guard, and Out-of-Band `Verification Tier 2` clean-room evidence.

## 2. *Blocking-Only* Rubric & Three-Stage Goal-Backward Audit

1. ***Blocking-Only* Rubric (`0` Cosmetic Nitpick Loops):** The Critic MUST reject **exclusively** on falsifiable contract breaches, broken mathematical or type invariants, missing negative/fail-before-fix tests, unauthorized file mutations ($\Delta W \not\subseteq W(s_i)$ -> `FAIL_SCOPE`), security/OpSec leaks, `Gate C` substrate/Backmatter/table violations, or falsely claiming unexecuted remote CI/CD or missing-binary checks as `PASS` instead of `UNCERTIFIED`. Subjective naming preferences, stylistic micro-opinions, or unrequested refactorings MUST NEVER trigger `FAIL_IMPL` (non-blocking observations belong strictly in `residual_risks` on a `PASS` verdict).
2. **Three-Stage Goal-Backward Audit (`Required Truths -> Existing Artifacts -> Wired Key Links`):**
   - **Stage 1 — `Required Truths`:** Extract every normative post-condition, error-code contract (`0 / 1 / 2`), and blast-radius boundary declared in the frozen `-stg.md`.
   - **Stage 2 — `Existing Artifacts`:** Verify on disk that every modified file lies strictly inside $W(s_i)$, implements complete non-stub logic (`0` `TBD`/`TODO`/`FIXME`/mock bypasses), and pairs positive tests with fail-closed negative tests.
   - **Stage 3 — `Wired Key Links`:** Trace call sites, `internal/cli` command registrations (`Help == Dispatch`), `internal/diag` error codes, Backmatter `governed_by:` / `depends_on:` / `plan_ref:` edges, and document links to confirm zero dead islands or broken references.

Any defect discovered across Stages 1–3 routes deterministically into the closed four-verdict state machine in `skills/engagement/critic/verdict-taxonomy/SKILL.md`.

## 3. Negative Operational Limits

- **Empirically Grounded PR Bounds (`<= 10` semantic code files AND `<= 400` semantic production LOC -> Blocking `FAIL_SCOPE`):** Grounded in SmartBear/Cisco and Google Sadowski (ICSE 2018) and enforced mechanically by `internal/guard/guard.go` (`err_blast_radius_exceeded`). Explicit typed exceptions (`google_lsc_mechanical_refactor` for compiler-verified mechanical renames/import rewrites; `lean4_machine_checked_proof` for kernel-verified Lean 4 proofs) are permitted strictly when zero hidden logic is smuggled (`docs/adr-graph/empirical-pr-bounds-and-mechanical-exceptions.md`).
- **Zero Local `UNCERTIFIED` on `PASS` (Mandatory Closed-Loop Dev Bounce-Back):** The Critic MUST NEVER emit `verdict: PASS` when ANY locally executable basal verification proof (fail-before-fix run, unit/race test, clean-room Docker probe, Lean 4 proof, or live harness PTY activation) is missing or marked `UNCERTIFIED`. Only strictly post-push remote CI/CD workflows (`remote_ci_pending` / GitHub Actions / SLSA) may appear in `uncertified:` on `PASS`. Any local basal gap MUST trigger `FAIL_IMPL` bouncing the branch back to Dev for remediation and `attempt: 2` re-audit (enforced mechanically by `guard.critic_seal_integrity`).
- **No Speculative Fixes:** Because the Critic holds zero write tools, findings MUST name exact `file:line` coordinates and violated contract clauses so the Coordinator can route remediation cleanly without guesswork.

<!-- meta:start -->
```yaml
id: GALDRA-CRITIC-READ-ONLY-AUDIT-SKILL
title: "Read-Only Audit & Goal-Backward Verification Skill"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-23T19:40:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "skills/engagement/prx/development/SKILL.md"
  - "docs/axioms-graph/document-substrate.md"
  - "docs/adr-graph/strategic-refraction-over-minor-atomization.md"
status: active
```
<!-- meta:end -->
