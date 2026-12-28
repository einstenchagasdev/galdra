---
name: delivery-issue
description: "Scale-Invariant Issue Formulation, Pre-Flight Tracker Routing, and Backlog Triage Skill (/issue). Activate when capturing fast raw issue drafts (--draft), compiling ideas into falsifiable 4-tuple GitHub issues with explicit Target-Repo != Subject routing (#42), or triaging an open backlog Q before /meta-plan."
---

# Issue Protocol Skill — Scale-Invariant 4-Tuple Intake, Tracker Routing, and Backlog Triage

> Scope: Canonical issue-lifecycle delivery skill (`skills/delivery/issue/SKILL.md`) governing fast local draft capture (`/issue --draft`), structured GitHub issue promotion (`/issue`), and deterministic backlog triage (`/issue triage`), governed by `docs/adr-graph/issue-arena-and-routing.md` and advancing `#42` and `#28`.

## Skill Binding

```yaml
trigger: "Invoking /issue, /issue --draft, or /issue triage; formulating a bug report, enhancement, QA escape finding, or architectural RFC; verifying Target Repo != Subject Component routing before gh issue create; or auditing an open backlog Q prior to /meta-plan"
galdra_primitives:
  - "galdra audit . --json"
  - "galdra dag check --json"
cognitive_scope: "Problem-World Issue Architect — enforce Jackson's (W, R) vs S separation via the scale-invariant 4-tuple (W, R, A(x), O(x)) + Veto(H0), preserve fan-out speed via --draft, execute the 5-step Pre-Flight tracker-boundary gate with explicit -R owner/repo before any outbound gh issue create, and partition live backlogs Q via Boolean predicates without mixing M/C/O wave classes"
exit_gate: "Fast drafts saved locally in <3s with zero outbound calls; promoted issues pass 5-step Pre-Flight (explicit -R owner/repo != confused with subject, duplicate probe, 4-tuple + Veto(H0), OPSEC scrub, sovereign confirmation) and emit verbatim live URL receipt; triage emits closed ATTACK / BACKLOG / REFINE / CLOSE partition"
```

## 1. Core Laws (Problem + Judge Invariant & Two-Speed Ergonomics)

- **Invariant 4-Tuple + Cost-of-Inaction Veto (Tiers S & M):** Every promoted GitHub issue freezes strictly the **Problem and the Judge**:
  $$\mathcal{I}_{\text{issue}} = \big(W,\; R,\; A(x),\; \mathcal{O}(x)\big) \quad + \quad \text{Veto}(H_0)$$
  - **$W$ (Problem World):** Observed empirical facts or incident trace before guessing any implementation.
  - **$R$ (Desired World Effect):** Non-negotiable requirement ($V_{\text{core}} \in \{0, 1\}$) framed in Problem-World terms.
  - **$A(x)$ (Untouched Baseline / Reproducer):** Reproducible failing state or measured baseline prior to edits.
  - **$\mathcal{O}(x)$ (Deterministic Exit Judge):** Exact command, test, or metric proving $R$ holds without regressions, linking `Issue #N -> a.b.c.d-stg.md -> PR -> -prx.md -> Test ID`.
  - **$\text{Veto}(H_0)$:** Explicit proof that the cost of inaction justifies engineering and maintenance cost.
- **No Premature Solution Arena in S/M Issues:** Competing implementation hypotheses $\mathcal{H} = \{H_1, H_2, \dots\} \to x^*$ live in `-stg.md` contracts during execution—never stuffed into bug reports or routine enhancements. Full competing-option arenas appear inside an issue **only in Tier L (Architectural RFC)**.
- **Tracker Boundary Law (`Target Repo != Subject Component`, `#42`):** Never infer the target GitHub repository from a mentioned component name (e.g., a child repo or plugin). Always bind `-R <owner/repo>` explicitly to the pinned canonical tracker and fail closed on any unconfirmed cross-repo switch.
- **Zero-Friction Capture Law:** Never interrogate or block rapid ideation. Separate instant local capture (`--draft`) from deliberate GitHub promotion (`/issue`).

## 2. Three Operational Modes

1. **Mode 1 — Fast Local Capture (`/issue --draft <raw thought>`):**
   - Record the raw idea, timestamp, and suspected subject component locally (off-Git scratch or local draft inbox) with zero interrogation, zero duplicate scan, and zero network mutation.
   - *Verification Check:* Zero `gh issue` commands executed; draft captured cleanly in one turn.
2. **Mode 2 — GitHub Promotion Compiler (`/issue <seed or draft>`):**
   - Select tier weight: **Tier S** (bug/micro-fix: 4-tuple + $\text{Veto}(H_0)$ + Non-Goals), **Tier M** (enhancement/QA finding: adds exclusive `M/C/O` class, affected layer, and $\Delta\Sigma$), or **Tier L** (architectural RFC: adds competing options $\mathcal{H}$, compatibility/migration, and `Gate S0` if class `M`).
   - Execute the **5-Step Pre-Flight Gate (`#42`)**:
     - Step 1 (`Boundary Resolution`): Confirm explicit `-R <owner/repo>` distinct from subject component prefix (e.g., `feat(<subject>): ...`).
     - Step 2 (`Duplicate Probe`): Query open issues in the pinned target repo via read-only `gh issue list --repo <owner/repo>` (or REST API).
     - Step 3 (`Contract & OPSEC Check`): Verify $(W, R, A(x), \mathcal{O}(x)) + \text{Veto}(H_0)$, Non-Goals, labels, strict English, zero PII/IPs/secrets, and zero Markdown tables.
     - Step 4 (`Outbound Sovereign Gate`): Present target repo, title, tier, and 4-tuple summary for explicit human confirmation before invoking `gh issue create -R <owner/repo>`.
     - Step 5 (`Verbatim Receipt`): Return exact live issue URL, number, target repo, title, and labels.
   - *Verification Check:* Explicit `-R owner/repo` passed to `gh issue create`; live URL returned and verified non-duplicate.
3. **Mode 3 — Backlog Triage & Problem Identification (`/issue triage`):**
   - Read open backlog $Q$ passively (`0` remote mutations) and evaluate each $q \in Q$ via Boolean predicates: $C(q)$ (acts on core value flow), $V_{H_0}(q)$ (passes $\text{Veto}(H_0)$), $F(q)$ (valid 4-tuple $W, R, A(x), \mathcal{O}(x)$ with single exclusive `M/C/O` class and zero duplicate), $B(q) := B_{\text{field}}(q) \lor B_{\text{graph}}(q)$ (blocks live field execution or unblocks downstream nodes), and Gate S0 admissibility $G_{S0}(q) := (\text{class}(q) \neq \text{M}) \lor D(q)$ where $D(q)$ asserts `basal_data_refs > 0`.
   - Assign every $q \in Q$ into **four strictly pairwise-disjoint buckets** by deterministic sequential precedence:
     - Precedence 1 — **`CLOSE / ISOLATE`:** $\neg C(q) \lor \neg V_{H_0}(q)$ (off-core or defeated by cost of inaction).
     - Precedence 2 — **`REFINE`:** $C(q) \land V_{H_0}(q) \land (\neg F(q) \lor \neg G_{S0}(q))$ (missing $A(x)$/oracle, premature $S$-without-$W$, mixed `M/C/O`, or Class `M` blocked by Gate S0 `basal_data == 0`).
     - Precedence 3 — **`ATTACK`:** $C(q) \land V_{H_0}(q) \land F(q) \land G_{S0}(q) \land B(q)$, ordered along the directional spine `O (basal/unblock) -> M (ground model) -> C (Go refinement) -> O (packaging)`.
     - Precedence 4 — **`BACKLOG`:** $C(q) \land V_{H_0}(q) \land F(q) \land G_{S0}(q) \land \neg B(q)$, handed cleanly to `/meta-plan` after `ATTACK` closes.
   - *Verification Check:* `100%` of open issues partitioned disjointly (`|CLOSE| + |REFINE| + |ATTACK| + |BACKLOG| == |Q|`) with exclusive `M/C/O` tags and zero unauthorized closures.

## 3. Activation Evals (Positive & Negative Controls)

- **Positive Activation Eval:** Operator types `/issue --draft speed up PR preview diffing` during brainstorming, or asks to compile and file an issue about a sibling component into `einstenchagasdev/galdra`, or asks to run `/issue triage` across all open issues -> **ACTIVATE `delivery-issue`**.
- **Negative Non-Activation Eval:** Operator asks to present or review an existing Pull Request diff (`galdra pr review`) or commit code on a `.d` branch -> **DO NOT ACTIVATE `delivery-issue`** (delegate to `delivery-pr-review` or `delivery-pr-and-dag`).

<!-- meta:start -->
```yaml
id: GALDRA-DELIVERY-ISSUE-SKILL
title: "Issue Protocol Skill — Scale-Invariant 4-Tuple Intake, Tracker Routing, and Backlog Triage"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-28T00:55:00Z
updated_at_utc: 2026-12-28T00:55:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/adr-graph/issue-arena-and-routing.md"
  - "docs/adr-graph/singularity-fde-order.md"
  - "docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md"
status: active
```
<!-- meta:end -->
