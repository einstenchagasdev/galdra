# Judiciary Seal Integrity and Closed-Loop Critic-to-Dev Bounce-Back

> Upward: `ARCHITECTURE.md` · Scope: normative Power 3 Judiciary decision forbidding sealed `*-prx.md` receipts with locally executable `UNCERTIFIED` gaps or non-`PASS` verdicts, enforcing deterministic closed-loop `FAIL_IMPL -> Dev Fix -> Re-Audit` recovery inside `internal/guard/guard.go` and Critic skills.

- **Status:** Accepted
- **Date:** 2026-12-23
- **Decision Class:** Class 1 (Foundational Governance & Verification Integrity)
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of Galdra's Separation of Powers Judiciary gate (`internal/guard/guard.go` and `skills/engagement/critic/`), facing a live defect in PR #14 where a Read-Only Critic recorded two locally executable basal gaps under `uncertified:` yet emitted `verdict: PASS` and sealed into `main` without mechanical rejection, we decided for **Fail-Closed Judiciary Seal Integrity (`guard.critic_seal_integrity`) Restricting `PASS`-Allowed `UNCERTIFIED` Strictly to Post-Push Remote CI and Forcing Closed-Loop Critic-to-Dev Bounce-Back** and neglected permissive prose-only Critic guidelines ($H_0$) and blocking pre-push commits on remote GitHub Actions, to guarantee that every locally runnable basal proof executes before sealing, accepting one extra Dev-to-Critic remediation cycle whenever a local verification proof is omitted.

## Context & Drivers

- `[OBSERVED]` In PR #14 (`1.2.0.5`), `1.2.0.5-prx.md` sealed with `verdict: PASS` despite recording two locally runnable gaps (`Pre-authoring failing run` and `Live Antigravity harness activation`) under `uncertified:`, because `internal/guard/guard.go` only checked append-only history on existing receipts and never validated sealed verdict integrity.
- `[OBSERVED]` High-reliability automation engineering—SpaceX closed-loop flight-software verification (shift-left automated telemetry assertions blocking merge), Palantir Gödel local-equals-CI verification parity, and Robotic Process Automation (RPA) closed-loop exception-handling state machines (IEEE 2755 / ISO/IEC 42001)—requires every detected verification exception to route back into a deterministic remediation loop rather than logging a footnote and proceeding to production.
- `[OBSERVED]` Lauren Tan's `pstack` ("Able to Fail" verification standard) establishes that a check never observed failing on a broken variant proves nothing and cannot certify a change.
- **Ranked Drivers:** (1) Zero silent leakage of locally unverified basal claims onto `main`; (2) Deterministic closed-loop `Critic -> Dev -> Critic` remediation; (3) Machine-checked correspondence between Go guard logic and formal specification.

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Prose-Only Critic Rules Without Mechanical Seal Sensor):** Good: zero Go parsing code in `internal/guard/`. Bad: failed in production on PR #14 by allowing locally testable `UNCERTIFIED` gaps to seal as `PASS` and merge onto `main`. Defeated empirically.
- **Option 1 (Ban All `UNCERTIFIED` Entries Unconditionally Before Commit):** Good: maximal strictness. Bad: creates a circular deadlock because remote GitHub Actions CI (`Security Gate` / `Verify`) cannot execute until after `git commit` and `git push`.
- **Option 2 (Chosen — Remote-Only `UNCERTIFIED` Whitelist + Fail-Closed `guard.critic_seal_integrity`):** Good: allows strictly post-push remote CI/SLSA items under `uncertified:` on `PASS`, while rejecting (`exit 2`, `err_critic_seal_invalid`) any `mutability: sealed` receipt missing `## Critic Verdict Log`, lacking terminal `verdict: PASS`, carrying non-empty `blocking_findings`, or containing any locally executable `UNCERTIFIED` gap—forcing `FAIL_IMPL` bounce-back to Dev. Bad: requires Dev/Coordinator to attach complete local empirical proofs (fail-before-fix, Docker, live PTY) before invoking the Critic.

## Decision Outcome & Optional Topological Delta

We will enforce **Judiciary Seal Integrity** mechanically in `internal/guard/guard.go` (`checkCriticSealIntegrity`, `err_critic_seal_invalid`, `exit 2`) and normatively in `skills/engagement/critic/read-only-audit/SKILL.md` and `skills/engagement/critic/verdict-taxonomy/SKILL.md`. A Read-Only Critic MUST emit `FAIL_IMPL` (triggering closed-loop bounce-back to Dev for remediation and `attempt: 2` re-audit) whenever any locally runnable basal verification proof is missing or `UNCERTIFIED`. Only strictly post-push remote CI/CD workflows may appear in `uncertified:` on a `PASS` verdict.

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Converts the Read-Only Critic from an advisory footnote writer into a fail-closed Power 3 gate; formally proven in Lean 4 (`proofs/JudiciaryAndModularity.lean`: `judiciary_seal_soundness` and `closed_loop_bounce_back`); prevents future PR #14-class escapes mechanically at `pre-commit` and CI.
- **Negative Limits:** Relies on structured YAML fields inside `## Critic Verdict Log` and keyword classification (`isAllowedRemoteUncertified`); deliberately mislabeling a local gap with fake "remote GitHub Actions" prose still requires human PR review and Read-Only Critic honesty.
- **Security Surface Delta (`DeltaSigma`):** Hardens Galdra's internal verification trust boundary (Power 3 Judiciary) with zero external dependencies and fail-closed `exit 2` semantics.

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Enforced by `TestCheckCriticSealIntegrity` in `internal/guard/guard_test.go`, `proofs/JudiciaryAndModularity.lean`, and clean-room Docker Probes 8–9 in `scripts/test-adversarial-docker.sh`.
- **Reversal Path:** Supersede this ADR and adjust `checkCriticSealIntegrity` in `internal/guard/guard.go`.
- **Review Trigger:** Re-evaluate immediately if any locally executable defect slips onto `main` under a `PASS` receipt despite `guard.critic_seal_integrity`.

## Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`, `docs/axioms-graph/separation-of-powers.md`
- **Governed Skills & Sensors:** `internal/guard/guard.go`, `skills/engagement/critic/read-only-audit/SKILL.md`, `skills/engagement/critic/verdict-taxonomy/SKILL.md`, `proofs/JudiciaryAndModularity.lean`
- **Sibling ADRs (zero silent contradiction verified):** Complements `docs/adr-graph/empirical-pr-bounds-and-mechanical-exceptions.md` and `docs/adr-graph/legislative-mode-and-phi-scheduling.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-JUDICIARY-SEAL-INTEGRITY
title: "Judiciary Seal Integrity and Closed-Loop Critic-to-Dev Bounce-Back"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-23T19:40:00Z
updated_at_utc: 2026-12-23T19:40:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
status: active
```
<!-- meta:end -->
