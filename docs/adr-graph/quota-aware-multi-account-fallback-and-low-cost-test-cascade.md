# Quota-Aware Multi-Account Fallback and Low-Cost Test Cascade

> Upward: `ARCHITECTURE.md` · Scope: governance for cost-aware chained algorithmic testing on low-cost models (`Gemini Hydrogen (Low)`) and explicit-consent multi-account harness quota fallback (`agy-quotas` secondary slots) without exhausting primary interactive quotas or leaking credentials.

Date: 2026-12-25 | Status: Accepted

## 1. Y-Statement Executive Summary

In the context of multi-step user-side E2E and clean-room Docker chained algorithmic tests across Antigravity CLI harnesses, facing 5-hour quota exhaustion when running chained tests on frontier models or on the user's primary interactive account, we will adopt **a FrugalGPT-Inspired Low-Cost Test Cascade (`Gemini Hydrogen (Low)` for chained tests) with Explicit-Consent Multi-Account Quota Fallback across isolated secondary slots** and neglect both running tests on the primary interactive slot ($H_0$) and silently rotating accounts without human permission, to sustain high-volume chained verification at minimal token cost with zero primary-session disruption, accepting explicit operator opt-in and strict zero-PII slot abstraction.

## 2. Context & Drivers

- `[OBSERVED]` Cost-aware LLM serving research (`FrugalGPT`, Stanford 2023; `RouteLLM`, LMSYS 2024) demonstrates that cascading low-cost models behind deterministic verifiers achieves equivalent verification coverage while cutting frontier token burn by over an order of magnitude, paired with rate-limit/quota fallback orchestration across healthy slots.
- `[OBSERVED]` Live host telemetry (`agy-quotas`) exhibits asymmetric 5-hour quota depletion across isolated secondary harness profiles (e.g., one secondary slot hitting `0%` 5h remaining while sibling secondary slots hold `94%–99%`), confirming that static single-slot test pinning stalls long chained suites unnecessarily.
- `[OBSERVED]` Executing automated E2E tests against the primary interactive profile risks exhausting the operator's active session quota and contaminating primary conversation state.
- **Ranked Drivers:** (1) Preserve `100%` of primary interactive account quota during automated testing; (2) Maximize chained test depth per token via low-cost tier execution (`Gemini Hydrogen (Low)`) behind deterministic Go/Docker oracles; (3) Enforce explicit human consent and strict OPSEC hygiene (zero emails, tokens, or account identities in Git).
- **Decision Class:** `type_2_high_cost` (governs test-runner orchestration policy, secondary-profile isolation, and quota telemetry routing).
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`).

## 3. Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Single Secondary Slot on Medium/High Frontier Model):**
  - *Good, because* it uses a single fixed command invocation with zero slot-selection logic.
  - *Bad, because* a single exhausted 5-hour slot aborts chained test suites immediately and medium/high models waste tokens on tasks already validated by deterministic Docker/Go/Lean oracles. Defeated by cost and resilience drivers.
- **Option 1 (Automatic Unprompted Rotation Across All Accounts Including Primary):**
  - *Good, because* it maximizes raw pool capacity with zero operator interaction.
  - *Bad, because* silent credential switching violates human sovereignty and risks draining the operator's live primary interactive session.
- **Option 2 (Chosen — Low-Cost Test Cascade + Explicit-Consent Secondary Slot Fallback):**
  - *Good, because* automated user-side chained tests default to `Gemini Hydrogen (Low)` behind deterministic Face B verifiers (unit tests, Docker probes, `galdra dag check`, Lean 4), escalating to stronger models only on architectural design or Read-Only Macro-Critic audits. When the operator grants explicit authorization, the test orchestrator queries live 5h/weekly quota telemetry (`agy-quotas --json`), strictly excludes the primary interactive slot, skips any slot below a `15%` 5h floor, and selects the highest-remaining isolated secondary slot (`slot_2`, `slot_3`, `slot_4`) with deterministic failover on HTTP 429 / quota exhaustion.
  - *Bad, because* operators must explicitly grant fallback permission per campaign and maintain isolated profile directories outside repositories.

## 4. Decision Outcome & Optional Topological Delta

We will adopt **the Low-Cost Test Cascade (`Gemini Hydrogen (Low)`) and Explicit-Consent Secondary Multi-Account Quota Fallback** across Galdra's test harnesses and operational documentation. The tie-breaking driver is strict isolation of the primary interactive session combined with zero-PII slot abstraction in all tracked files.

```text
Explicit Human Permission -> Query agy-quotas --json (exclude primary slot)
  ├─ Select max(gemini_5h_pct >= 15%) secondary slot
  ├─ Execute chained Docker/OSS user-side tests on Gemini Hydrogen (Low)
  ├─ Verify outputs strictly via deterministic Face B oracles (Go/Docker/Lean)
  └─ On 429 / quota < 15% -> Failover to next healthy secondary slot (never primary)
```

## 5. Consequences, Negative Limits & Security Surface Delta

- **Positive:** Sustains multi-step chained user-side tests inside clean-room Docker without depleting frontier or primary session quotas; turns real secondary-slot quota exhaustion (`0%`) into a non-blocking failover event; keeps Git history 100% free of personal emails or OAuth material.
- **Negative Limits:** Low-cost models can produce slightly higher syntax retry rates on complex code generation, requiring strict Face B compilation/test gates (`N_max = 3`) and reserving Read-Only Macro-Critic audits for stronger models (`Gemini Neon (Medium)`).
- **Security Surface Delta:** `Positive Hardening (Credential & Profile Isolation)`. Strictly forbids reading/copying OAuth tokens into containers or committing personal account identifiers (`err_opsec_leak`, `exit 2`).

## 6. Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Verified by live secondary-slot quota telemetry (`agy-quotas` excluding primary slot and skipping exhausted `0%` slot), chained `Gemini Hydrogen (Low)` user-side external-DAG Docker test receipts (`scripts/test-user-side-external-dag-docker.sh`), and OPSEC regex scans confirming `0` personal email or token hits in Git.
- **Reversal Path:** Supersede this ADR and revert automated test runners to a single statically named secondary profile without quota polling.
- **Review Trigger:** Re-evaluate if harness providers introduce unified workspace billing or native server-side quota pooling that eliminates per-slot 5-hour limits.

## 7. Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Specs & Skills:** `docs/spec-graph/distribution-and-ci.md`, `skills/engagement/prx/verification-tiers/SKILL.md`
- **Sibling ADRs:** Complements `docs/adr-graph/intermediate-branch-ci-flow-fsm-and-isolated-test-profiles.md` and `docs/adr-graph/algorithmic-epistemology-uncertainty-to-verifiable-proof.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-QUOTA-FALLBACK-AND-LOW-COST-CASCADE
title: "Quota-Aware Multi-Account Fallback and Low-Cost Test Cascade"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-25T05:15:00Z
updated_at_utc: 2026-12-25T05:15:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/intermediate-branch-ci-flow-fsm-and-isolated-test-profiles.md"
status: active
```
<!-- meta:end -->
