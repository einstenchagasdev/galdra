---
name: galdra-engagement-prx-development
description: "Development Protocol Skill (`.d`) — Strategic Refraction Execution & Receipt Sealing. Activate when: Refracting a frozen parent contract (a-stg.md, a.b-stg.md, or k>=2 a.b.c-stg.md) into write-disjoint .d slices (W(Delta) <= 16) or executing a frozen -stg.md step to sealed -prx.md closure"
---

---
name: galdra-engagement-prx-development
description: "Development Protocol Skill (`.d`) — Strategic Refraction Execution & Receipt Sealing. Activate when: Refracting a frozen parent contract (a-stg.md, a.b-stg.md, or k>=2 a.b.c-stg.md) into write-disjoint .d slices (<= 12 files hard cap) or executing a frozen -stg.md step to sealed -prx.md closure"
---

# Development Protocol Skill (`.d`) — Atomic DAG Execution & Receipt Sealing

> Scope: Plane 2 atomic execution skill governing `.d` DAG decomposition (`a.b.c.d-stg.md`), write-disjoint parallel worker dispatch (`<= 4` workers), zero-token mechanical locks (`Git` and `GIT=NO`), `FAIL_SCOPE` containment, closed-loop token economy, Two-Level `Read-Only Critic` verdicts appended in `## Critic Verdict Log` (`0` `-crt.md` files), and receipt sealing (`a.b.c.d-prx.md`).

## Skill Binding

```yaml
trigger: "Refracting a frozen parent contract (a-stg.md, a.b-stg.md, or k>=2 a.b.c-stg.md) into write-disjoint .d slices (<= 12 files hard cap) or executing a frozen -stg.md step to sealed -prx.md closure"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Atomic DAG Execution (.d) — Strategist freezes and Coordinator dispatches bounded Execution Workers inside W(s_i), runs Out-of-Band Tier 1/2 oracles, routes Micro/Macro Read-Only Critic verdicts into ## Critic Verdict Log, and seals a.b.c.d-prx.md"
exit_gate: "-stg.md sha256sum intact, touched files <= W(s_i) (0 FAIL_SCOPE), Out-of-Band Tier 1 exit 0, Micro/Macro Critic PASS appended verbatim under ## Critic Verdict Log inside a.b.c.d-prx.md, and mutability: sealed"
```

## 1. Phase-Lock Invariant & Two-File Execution Dyad

This skill transforms a frozen parent contract (`a-stg.md`, `a.b-stg.md`, or multi-step $k \ge 2$ `a.b.c-stg.md`) into verified code and sealed empirical receipts (`a.b.c.d-prx.md`) with strictly **zero `-crt.md` files**:

- **Artifact Dyad:** Resides inside `stg-prx-graphs/v<a>/a.b/` as version-first pairs: `a.b.c.d-stg.md` (`mutability: frozen`) and `a.b.c.d-prx.md` (`mutability: living` during `pending-audit` -> `mutability: sealed` upon Critic `PASS`).
- **Phase Lock ($d \ge 1$):** While constructing on `release/a.b` (or hotfix branch), `(a, b, c)` is strictly frozen and only `d` increments: $(a, b, c, d) \to (a, b, c, d+1)$.
- **Seal ($d_{\max} \to 0$):** Once the terminal wave passes Out-of-Band `Verification Tier 2` and **Macro-Critic `PASS`**, `d` resets to `0` upon promotion to `main`.

## 2. Mathematical DAG Axioms

Decomposing parent scope $\Delta$ into atomic steps $s_1, \dots, s_k$ MUST satisfy three invariants:

1. **Exact Coverage:** Every requirement in $\Delta$ is covered, and no unauthorized work enters: $\bigcup_{i=1}^{k} \text{Scope}(s_i) = \Delta$.
2. **Write-Disjoint Parallelism:** Two steps $s_i, s_j$ may execute concurrently in the same wave if and only if they share no causal dependency and have strictly disjoint write sets:

$$s_i \parallel s_j \iff (s_i \not\prec s_j) \;\land\; (s_j \not\prec s_i) \;\land\; W(s_i) \cap W(s_j) = \emptyset$$

   - Parallel waves reserve contiguous numbers $\{d+1, \dots, d+m\}$ ($m \le 4$) under the locked $(a, b, c)$.
   - Shared central files (`main.go`, `go.mod`, `Makefile`, `goals.md`) NEVER enter parallel waves; they execute in a dedicated serial wave or under the Coordinator alone.
   - **Weighted Blast-Radius Budget ($W(\Delta) = 2|A| + 1|M \cup D \cup R| \le 16$):** Added files (`[A]`, weight `2`) carry double epistemic responsibility over modifications/deletions/renames (`[M/D/R]`, weight `1`). Keep each refracted `.d` slice within `W(Delta) <= 16` (at most `8` all-new files or `16` pure modifications), enforced mechanically by `galdra dag check` (`err_blast_radius_exceeded`) and Read-Only Critic (`FAIL_SCOPE`). Slices exceeding `16` MUST be refracted into orthogonal `.d` steps before commit.
3. **Build Monotonicity:** Every sealed step leaves the repository green under Tier 1 mechanical gates: $\forall d \in \{1..k\},\ \text{Tier1}(v_d) = \text{PASS}$.

## 3. Closed-Loop Execution, Role Separation & Three Zero-Token Mechanical Locks

Use a bounded sequential loop (`bounded_loop`) by default for cohesive slices and fan out into parallel waves (`parallel_graph`) ONLY for `>= 3` genuinely disjoint branches. Protect Coordinator context by passing state through disk artifacts (`-stg.md`, `-prx.md`, oracle logs) rather than chat summaries, and block LLM Critic invocation whenever Tier 1 mechanical checks fail:

1. **Immutability Lock (`sha256sum`):** Coordinator hashes every frozen `-stg.md` prior to worker dispatch and re-verifies before sealing; any silent drift halts immediately.
2. **Write-Scope Containment Lock (`FAIL_SCOPE` Trigger):** Coordinator verifies $\Delta W \subseteq W(s_i)$ after every worker via `git diff --name-only` (or pre/post `find ... -type f -exec sha256sum {} +` tree manifest diff when `GIT=NO`). Any unauthorized path ($\Delta W \setminus W(s_i) \neq \emptyset$) triggers immediate `FAIL_SCOPE` and path revert before any retry.
3. **Worktree Isolation & Serial Merge Queue (`Git`) vs. Serial Lock (`GIT=NO`):** In Git-backed repositories, 2–4 concurrent workers run in isolated `git worktree` checkouts off `release/a.b` and integrate through a **serial merge queue** re-running Out-of-Band Tier 1 after each merge. Under `GIT=NO`, execute mutations strictly serially verified by pre/post SHA-256 tree manifests.

## 4. Four-Verdict Failure Routing

Governed by `skills/engagement/critic/verdict-taxonomy/SKILL.md`:

- **`FAIL_SCOPE`:** Revert unauthorized paths immediately, append `FAIL_SCOPE` to `## Critic Verdict Log`, and re-run strictly inside $W(s_i)$ (`0` silent scope expansion).
- **`FAIL_IMPL` (Attempt `#2` Anti-Loop Escalation, Hard Cap `<= 3`):** Keep `-prx.md` `living` (`pending-audit`) and dispatch a targeted Worker fix. If `attempt: 2` repeats the same broken invariant or exhibits zero semantic progress, halt blind retries immediately and escalate to Strategist / human circuit breaker.
- **`FAIL_SPEC`:** Immediate **Hard Halt** (`0` worker retries, `0` Coordinator improvisation) for Strategist supersession (`supersedes:` or pre-seal `fixes: a.b.c.d`).
- **`PASS`:** Coordinator appends `PASS` to `## Critic Verdict Log`, records `commit_anchor:`, and flips `-prx.md` to `mutability: sealed` (`status: active`).

## 5. Canonical Anatomy of `a.b.c.d-stg.md` & `a.b.c.d-prx.md`

- **Frozen Step (`a.b.c.d-stg.md`):**
  1. **Objective & Parent Contract:** Single atomic goal and pointer to parent `a-stg.md`, `a.b-stg.md`, or `a.b.c-stg.md`.
  2. **DAG Coordinates:** `wave`, `depends_on`, and `fixes` (if pre-seal integration fix).
  3. **Pinned `read_scope` & `write_scope` ($W(s_i)$):** Exact file globs/paths inside fenced `text` blocks.
  4. **Implementation Contract & Tier 1 Gate:** Exact target behavior and runnable positive + negative Tier 1 command.
- **Sealed Receipt (`a.b.c.d-prx.md` — sole execution & audit record, `0` `-crt.md`):**
  1. **Execution Summary:** Commit digest on `release/a.b` (or `GIT=NO` tree digest), wave, and `sha256sum` match of frozen `-stg.md`.
  2. **Mechanical Lock Receipts:** `write_scope` check (`PASS`), Out-of-Band Tier 1 command + `exit 0`, and explicit `UNCERTIFIED: <reason>` for any unexecuted remote CI/CD gate.
  3. **Plan vs. Practice Delta (`## Plan vs. Practice Delta`):** Mandatory section documenting any execution deviation (or `none` when 1:1).
  4. **Critic Verdict Log (`## Critic Verdict Log` — Append-Only):** Chronological fenced `yaml` log recording every Critic attempt, terminating in `PASS` prior to seal.
  5. **Terminal Release Closure (final `d_max` receipt only):** Out-of-Band Tier 2 clean-room pass evidence, **Macro-Critic `PASS`**, and `tag_anchor: v<a.b.c>` in Backmatter.

<!-- meta:start -->
```yaml
id: GALDRA-PRX-DEVELOPMENT-SKILL
title: "Development Protocol Skill (`.d`) — Atomic DAG Execution & Receipt Sealing"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-22T05:57:00Z
governed_by:
  - "skills/engagement/stg/goals/SKILL.md"
  - "skills/engagement/prx/branching-and-release-gates/SKILL.md"
  - "skills/engagement/critic/read-only-audit/SKILL.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/strategic-refraction-over-minor-atomization.md"
status: active
```
<!-- meta:end -->
