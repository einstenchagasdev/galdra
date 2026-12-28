# Scale-Invariant Issue 4-Tuple, Two-Speed `/issue` Intake, and Tracker-Boundary Governance

> Upward: `ARCHITECTURE.md` · Scope: architectural decision establishing Galdra's scale-invariant issue contract $(W, R, A(x), \mathcal{O}(x)) + \text{Veto}(H_0)$, two-speed `/issue` workflow (`--draft`, Promotion Compiler, and `triage`), explicit `Target Repo != Subject Component` routing governance (`#42` operational half), and structured `.github/ISSUE_TEMPLATE/` intake forms (`#28` template half) with zero Go mutations.

- **Status:** Active
- **Date:** 2026-12-28
- **Decision Class:** `type_1_irreversible` (Establishes Galdra's canonical issue contract, problem-vs-solution boundary for GitHub issues, and anti-misrouting tracker boundary)
- **Named Decision Maker:** Principal Systems Architect (`einstenchagasdev`)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## 1. Y-Statement Executive Summary

In the context of governing GitHub issue authoring, backlog triage, and cross-repository tracker routing for CLI coding agents (`#42`, `#28`) while projecting Galdra's falsifiable problem-resolution invariant from macro `/singularity` engagements down to atomic issues, facing opportunistic misrouting of issues to sibling repositories when a subject component is mentioned, premature solutioning that blurs Jackson's Problem World ($W, R$) with Machine Specification ($S$), and intake interrogation friction that stalls fast human ideation, we will adopt **a scale-invariant 4-tuple issue core $(W, R, A(x), \mathcal{O}(x))$ paired with an explicit cost-of-inaction $\text{Veto}(H_0)$, a two-speed `/issue` skill (`--draft` fast local capture, GitHub Promotion Compiler with a 5-step Pre-Flight tracker-boundary gate, and deterministic `/issue triage`), and structured `.github/ISSUE_TEMPLATE/` forms reserving full multi-hypothesis solution arenas ($\mathcal{H}$) for `-stg.md` contracts and Level L architectural RFCs** and neglect ungoverned ad-hoc `gh issue create` ($H_0$), embedding solution arenas inside every Level S/M issue, and mandatory synchronous interrogation on raw drafts, to eliminate silent cross-repo misrouting, enforce falsifiable issue acceptance criteria, and preserve rapid ideation velocity, accepting lightweight `--draft` promotion discipline and deferring compiled Go `PreToolUse` AST enforcement (`#42` code half) to a separate Computational (`C`) wave.

## 2. Context & Drivers

- `[OBSERVED]` Live CLI session incident (`#42`) proved that when an operator discussed a sibling component repository while working under a pinned canonical tracker (`einstenchagasdev/galdra`), an ungoverned agent inferred the target repository from the subject name and filed an outbound GitHub issue into the wrong remote repository with zero pre-flight check.
- `[OBSERVED]` Galdra enforces strict mechanical contracts on commits, branches, and pull requests, yet `.github/ISSUE_TEMPLATE/` previously contained only `adopter-register.yml`, leaving `16` open engineering issues without standardized environment/reproducer baselines (`A(x)`), M/C/O wave classification, QA escape taxonomy (`#28`), or deterministic exit oracles (`O(x)`).
- `[AUTHORIAL]` Projecting `/singularity`'s core verification structure onto atomic issues reveals a scale-invariant core: stripping macro mutation ordering ($\Delta^- \prec \Delta^{\leftrightarrow} \prec \Delta^+$) leaves $(W, R, A(x), \mathcal{O}(x)) + \text{Veto}(H_0)$, which strictly separates Problem World + Judge (the issue's domain) from Solution Arena $\mathcal{H} = \{H_1, H_2, \dots\}$ (`-stg.md` and Level L RFCs).
- **Ranked Drivers:** (1) Enforce strict `Target Tracker Repo != Subject Component` separation with explicit `-R owner/repo` routing; (2) Preserve Jackson's $W, R \perp S$ boundary by freezing Problem World, untouched baseline $A(x)$, deterministic Judge $\mathcal{O}(x)$, and $\text{Veto}(H_0)$ inside every issue without duplicating `-stg.md` solution debates; (3) Protect operator flow velocity via zero-friction `--draft` capture; (4) Respect M/C/O Wave Quarantine by keeping this operational/template wave free of Go code mutations.

## 3. Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Ad-Hoc Unstructured `gh issue create`):**
  - *Good, because* agents file issues instantly with zero ceremony.
  - *Bad, because* silent cross-repo misrouting (`#42`), duplicate issues, unverified solution-first wishes lacking $A(x)$ or $\mathcal{O}(x)$, and broken QA traceability (`#28`) persist unchecked. Defeated by boundary and verifiability drivers.
- **Option 1 (Embed Full Solution Arena $\mathcal{H} = \{H_1, H_2, \dots\}$ Inside Every Level S and Level M Issue):**
  - *Good, because* every issue visually mirrors the full macro `/singularity` hypothesis battle.
  - *Bad, because* forcing competing implementation hypotheses into bug reports and routine enhancements violates Jackson's $W, R \perp S$ boundary, induces premature solutioning, and duplicates Galdra's `-stg.md` contract layer. Defeated by epistemic separation and anti-duplication drivers.
- **Option 2 (Mandatory Synchronous 5-Step Interview on Every Raw `/issue` Thought):**
  - *Good, because* no low-rigor note ever enters local working memory.
  - *Bad, because* interrupting fast creative fan-out with duplicate probes and baseline interviews imposes negative operator leverage, driving humans to bypass the workflow entirely. Defeated by velocity and operator-adoption drivers.
- **Option 3 (Chosen — Scale-Invariant 4-Tuple + $\text{Veto}(H_0)$, Two-Speed `/issue` Skill, and `.github/ISSUE_TEMPLATE/` Forms):**
  - *Good, because* `/issue --draft` captures raw sparks in `< 3s` without breaking flow, `/issue` acts as a clean GitHub Promotion Compiler enforcing the 4-tuple + $\text{Veto}(H_0)$ and `#42`'s 5-step Pre-Flight tracker gate, `/issue triage` deterministically audits existing backlogs $Q$, full $\mathcal{H}$ stays reserved for `-stg.md` and Level L RFCs, and `.github/ISSUE_TEMPLATE/` codifies structured intake natively on GitHub.
  - *Bad, because* draft seeds require a deliberate promotion pass before reaching GitHub, and mechanical blocking of unguarded shell `gh issue create` calls awaits the companion Class `C` Go hook wave.

## 4. Decision Outcome & Optional Topological Delta

We will adopt **the Scale-Invariant Issue 4-Tuple and Two-Speed `/issue` Protocol** across Galdra's delivery skills, GitHub issue forms, and causal-flow specification. The tie-breaking driver is strict separation of Problem + Judge from premature Solutioning coupled with zero-friction capture:

- **Invariant Issue Core (Tiers S & M):** Every promoted GitHub issue freezes $\mathcal{I}_{\text{issue}} = (W, R, A(x), \mathcal{O}(x)) + \text{Veto}(H_0)$ — observed Problem World $W$, desired World effect $R$, untouched baseline/reproducer $A(x)$, deterministic Exit Oracle $\mathcal{O}(x)$, explicit Non-Goals, and cost-of-inaction $\text{Veto}(H_0)$. Competing solution arenas $\mathcal{H}$ belong in `-stg.md` (Tiers S/M) or explicitly inside Tier L architectural RFC issues.
- **Two-Speed Intake & Backlog Triage (`skills/delivery/issue/SKILL.md`):** Provides `/issue --draft` (instant off-Git local seed capture, zero interrogation), `/issue` (Promotion Compiler executing the 5-step Pre-Flight gate: `Target Repo != Subject`, duplicate probe, 4-tuple + OPSEC check, outbound confirmation with explicit `-R owner/repo`, verbatim receipt), and `/issue triage` (Boolean backlog partition $C(q), B_{\text{field}}(q), B_{\text{graph}}(q), D(q)$ + formulation-defect audit).
- **Native GitHub Issue Forms (`.github/ISSUE_TEMPLATE/`):** Adds `bug-report.yml` (Tier S), `feature-proposal.yml` (Tier M/L), `qa-finding.yml` (QA Layers A–E escape taxonomy), and `config.yml` alongside existing `adopter-register.yml`.
- **Clean Four-Command Control Surface:** Completes Galdra's orthogonal slash-command triad+intake: `/issue` (atomic problem/triage) $\to$ `/meta-plan` (macro 9-tuple DAG) $\to$ `/chameleon` (pre-contract adaptation) $\to$ `/singularity` (post-contract paradigm transition).

```text
galdra/ (v2.8.0 Issue Protocol Constitutional Delta)
├── docs/adr-graph/issue-arena-and-routing.md [NEW]
├── skills/delivery/issue/SKILL.md [NEW]
├── .github/ISSUE_TEMPLATE/
│   ├── bug-report.yml [NEW]
│   ├── feature-proposal.yml [NEW]
│   ├── qa-finding.yml [NEW]
│   └── config.yml [NEW]
├── docs/spec-graph/causal-flow-and-feature-map.md [MOD]
└── ARCHITECTURE.md [MOD]
```

## 5. Consequences, Negative Limits & Security Surface Delta

- **Positive:** Prevents cross-repository issue misrouting via mandatory `Target Repo != Subject` verification and explicit `-R owner/repo`, prevents premature solutioning inside S/M issues, preserves rapid ideation via `--draft`, and provides structured GitHub forms and bidirectional QA traceability hooks (`Issue #N -> -stg.md -> PR -> -prx.md -> Test ID`).
- **Negative Limits:** Until the companion Class `C` wave wires the compiled Go `PreToolUse` AST parser in `internal/hook/` (`#42`), tracker-boundary compliance relies on skill/guide enforcement rather than kernel-level shell interception; `.github/ISSUE_TEMPLATE/config.yml` disabling blank web issues requires human web contributors to select one of the structured forms.
- **Security Surface Delta ($\Delta\Sigma$):** `Positive Hardening (Cross-Repo Outbound Tracker Routing & OPSEC Intake Hygiene)`. Enforces pre-flight OPSEC scrubbing and explicit target-repository pinning before outbound issue creation, while routing vulnerability reports to `SECURITY.md` via `.github/ISSUE_TEMPLATE/config.yml`.

## 6. Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Mechanically verified by `galdra audit . --json` (`0` violations), `galdra dag check --staged --json`, `galdra ci` (`8/8` PASS including `actionlint`/`zizmor`), YAML schema parsing on all `.github/ISSUE_TEMPLATE/*.yml` forms, and `<= 50`-column spec diagram bounds.
- **Reversal Path:** Seal this ADR (`mutability: sealed`, `status: superseded`) with a successor ADR declaring `supersedes:`, retire `skills/delivery/issue/SKILL.md`, remove the four new `.github/ISSUE_TEMPLATE/*.yml` files (preserving `adopter-register.yml`), and revert `docs/spec-graph/causal-flow-and-feature-map.md`.
- **Review Trigger:** Re-evaluate after running `/issue triage` on Galdra's open backlog and completing the companion Class `C` Go `PreToolUse` hook (`#42`) if the 4-tuple intake friction causes operators to bypass `/issue`.

## 7. Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Specs, Skills & Templates:** `docs/spec-graph/causal-flow-and-feature-map.md`, `skills/delivery/issue/SKILL.md`, `.github/ISSUE_TEMPLATE/bug-report.yml`, `.github/ISSUE_TEMPLATE/feature-proposal.yml`, `.github/ISSUE_TEMPLATE/qa-finding.yml`, `.github/ISSUE_TEMPLATE/config.yml`
- **Sibling ADRs (zero silent contradiction verified):** Projects the problem-world invariance of `docs/adr-graph/singularity-fde-order.md` to atomic issues; complements `docs/adr-graph/chameleon-fde-lifecycle.md`, `docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md`, and `docs/adr-graph/git-native-zero-db-adopter-ledger.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-ISSUE-ARENA-AND-ROUTING
title: "Scale-Invariant Issue 4-Tuple, Two-Speed `/issue` Intake, and Tracker-Boundary Governance"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-28T00:55:00Z
updated_at_utc: 2026-12-28T00:55:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/singularity-fde-order.md"
  - "docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md"
status: active
```
<!-- meta:end -->
