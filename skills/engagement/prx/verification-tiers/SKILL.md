---
name: engagement-prx-verification-tiers
description: "Defines Universal 3-Tier Verification Semantics (Tier 1 mechanical, Tier 2 clean-room, Tier 3 field fire-tests), post-closure case-studies forensic persistence, and mandatory UNCERTIFIED honesty for unexecuted checks. Activate when executing out-of-band mechanical, clean-room, or field verification oracles prior to Read-Only Critic evaluation."
---

# Verification Tiers Skill — Universal 3-Tier Semantics

> Scope: Universal 3-Tier Verification Semantics (`Tier 1`, `Tier 2`, `Tier 3`) across software, plugins, intelligence, and external engagement, post-closure `case-studies/` forensic persistence, and mandatory `UNCERTIFIED` state honesty for unexecuted checks.

## Skill Binding

```yaml
trigger: "Executing Out-of-Band Tier 1 mechanical step checks, Tier 2 clean-room Minor/Patch closure, or Tier 3 field fire-tests prior to Critic evaluation"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Out-of-Band Deterministic Verifier — execute mechanical, clean-room, and field oracles outside Worker control; capture raw exit codes and digests for -prx.md; log unexecuted remote or missing-binary checks verbatim as UNCERTIFIED"
exit_gate: "Target Verification Tier exits 0 with raw empirical command/digest receipts recorded for -prx.md and zero falsified UNCERTIFIED claims ahead of Read-Only Critic review"
```

## 1. Universal 3-Tier Verification Semantics

`Verification Tier` strictly measures **empirical verification depth** — never agent capability or model rank:

- **Tier 1 — Out-of-Band Deterministic Mechanical Oracle (`0` judgment tokens, fail-closed):**
  - *Software / Toolchains:* Formatter (`gofmt`), static analysis (`go vet`), race-checked unit and negative contract tests (`go test -race`), invariant checker (`scripts/check-invariants.sh`), `govulncheck` (`0` CVEs), and negative 4-part SemVer manifest check.
  - *Harness Plugins (`constitution/engagement/prx/plugin-verification-gates/SKILL.md`):* `activeSurfaces` and `(Guide, Sensor)` parity, `< 5 ms` fail-closed hooks (`exit 2`), `SHA256SUMS`, `<= 6` skills, zero 4-part SemVer in `plugin.json`.
  - *Intelligence (`recognition/` & `hierarchy/`):* Deterministic probes and structural schema/link audits.
  - *External Engagement (`Topology 3` forks):* Fork Tier 1 test suite + upstream protocol isomorphism (`DCO 1.1` / `CLA`, `SPDX`, commit/changelog conventions).
- **Tier 2 — Clean-Room Integrated Closure:**
  - *Software / Toolchains:* Clean container execution verifying reproducible double-build SHA-256 identity, idempotent 2x install, zero-residue uninstall, and **Macro-Critic `PASS`** sealed on the terminal `a.b.c.d-prx.md` receipt.
  - *Harness Plugins:* Clean-room `install -> doctor -> ping -> hooks -> uninstall --purge-data` cycle with strictly zero host residue.
  - *Intelligence:* Exhaustive wave coverage, scope boundaries, and sealed disconfirming ACH hypotheses prior to `HUMAN GO`.
  - *External Engagement:* Complete **5-Segment Diplomatic Packet** (*Violated Invariant*, *Minimal Reproducer*, *Root Cause & Blast Radius*, *Trade-offs & Pre-Emptive Accusation Audit*, *Empirical Verification Receipt*) cleared by **Human Sovereign Signatory** line-by-line review.
- **Tier 3 — Field / Real-World Proof:**
  - *Software / Toolchains:* Comparative A/B or A/B/C field fire-test in isolated containers proving measurable operational gain.
  - *Harness Plugins:* Cold-start token/latency delta (`Delta T_boot`) and zero out-of-distribution (OOD) false-positive intent triggers.
  - *Intelligence:* Predictive validity confirmed by real ecosystem events.
  - *External Engagement:* Live maintainer reaction, net cognitive relief, merge/acceptance, and structured ACH assimilation of any `NACK` or review critique.

## 2. Forensic Persistence, `UNCERTIFIED` Honesty & Critic Handoff

1. **Post-Closure `case-studies/` Persistence (`0` Tarball Bloat):** Atomic `.d` slices rely exclusively on repository `tests/` (Tier 1). Integral Tier 3 field fire-tests execute strictly post-version-closure under `case-studies/<YYYY-MM-DD>-v<semver>/` (`01-execution-plan.md`, `02-empirical-results.md`, `artifacts/` + `SHA256SUMS`), excluded from binaries and published release tarballs.
2. **State Honesty & Remote Boundary (`UNCERTIFIED` Law):** Any check across Tiers 1–3 not empirically executed — including remote GitHub Actions workflows, OIDC/SLSA attestations, secret-gated registries, or absent local binaries (such as `govulncheck` or `zizmor` before provisioning) — MUST be recorded verbatim as `UNCERTIFIED: <reason>`. Claiming an unexecuted check as `PASS` triggers immediate Critic rejection (`FAIL_IMPL`).
3. **Delegation to Read-Only Critic:** Clean-context Micro/Macro Critic evaluation, *Blocking-Only* verdicts, and metamorphic classifier gates live strictly under `constitution/engagement/critic/` so verification mechanics and judicial review stay cleanly decoupled.

<!-- meta:start -->
```yaml
id: GALDRA-PRX-VERIFICATION-TIERS-SKILL
title: "Verification Tiers Skill — Universal 3-Tier Semantics"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "docs/axioms-graph/epistemic-layers.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/axioms-graph/document-substrate.md"
status: active
```
<!-- meta:end -->
