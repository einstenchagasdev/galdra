# Cartesian-Genealogical Graphs, Types of Exponentiality, and Bounded Diamond DAGs

**Epistemic Posture:** Constructive and falsificationist synthesis. Every major claim is explicitly tagged as `[LEAN4-PROVED]` (kernel-checked in Lean 4.37.1, zero Mathlib, zero `sorryAx`), `[EMPIRICAL]` (directly observed in compilation and verification runs), or `[AUTHORIAL HYPOTHESIS]` (open theoretical or applied conjecture subject to falsification).

## Abstract

Decision, search, and software-verification systems routinely fail at two opposite extremes: purely linear models lack the expressive capacity to represent branching contingencies, whereas unconstrained combinatorial products suffer exponential or factorial explosion ($b^n$, $n!$) that exhausts compute, capital, and human attention. This monograph synthesizes a formal mathematical architecture grounded in **Cartesian-Genealogical Graphs** over the two-dimensional state space $\mathcal{S} = H \times V$, where $H = \mathbb{N}$ indexes a horizontal primary spine and $V = \mathrm{List}(\mathrm{Sym})$ encodes finite vertical trajectories. Coupling Cartesian coordinates with rooted immediate parentage and a single natural ranking measure $\mu(h, v) = h + |v|$ yields extensional coordinate uniqueness, strict transitive acyclicity, root uniqueness, and finite termination (`L-001`..`L-007`) `[LEAN4-PROVED]`.

Building on this kernel, we establish a seven-regime taxonomy of exponentiality—spanning Babylonian/Bernoulli compounding, Pingala–Fibonacci additive recurrences, Verhulst logistic saturation, Galton–Watson branching processes, Impagliazzo–Paturi–Zane complexity hierarchies, and Kohlrausch–Tsallis–Hutchinson generalized scaling—culminating in **Regime 7: Bounded (Contained) Exponentiality in a Diamond DAG (`stg -> prx`)**, where internal path multiplicity expands as $w^k$ while a canonical join operator collapses external state cardinality to $O(1)$ `[AUTHORIAL HYPOTHESIS]`. We conclude with a Proof Compression methodology anchored on `parent_rank`, an applied Target Rate Inversion law across revenue, adoption, and problem-solving throughput, and a complete Falsification & Bias Ledger (`FP-01`..`FP-07`, `BIAS-01`..`BIAS-09`).

## 1. The Two-Axis Cartesian-Genealogical State Space

### 1.1 Minimal Invariant and Primordial Two-Axis Example
Rather than positing unverified universal representability over arbitrary manifolds, the architecture isolates a single minimal invariant: the orthogonal separation between **horizontal progression** ($H$) and **vertical internal expansion** ($V$) inside a rooted genealogical state space `[AUTHORIAL HYPOTHESIS]`. Let $\mathrm{Sym}$ be an arbitrary symbol type (alphabet-independent; finite alphabets such as $\{0, \dots, 25\}$ or $\mathbb{Z}$ are specializations). Define the Cartesian state space and root:

$$\mathcal{S} = H \times V = \mathbb{N} \times \mathrm{List}(\mathrm{Sym}), \qquad s = (h, v), \qquad r = (0, [])$$

To observe the exact structural gain over flat Cartesian products, consider two axes: countries $P = \{\mathrm{Brazil}, \mathrm{USA}, \mathrm{Germany}\}$ and tech hubs $T = \{\mathrm{S\tilde{a}o\ Paulo}, \mathrm{San\ Francisco}, \mathrm{Berlin}\}$. The raw product $P \times T$ instantiates $|P| \cdot |T| = 9$ ordered pairs, creating three pathologies:
- **Semantic Invalidity:** Cross-pairs such as $(\mathrm{Brazil}, \mathrm{San\ Francisco})$ are valid coordinates in $P \times T$ despite being causally and geographically false.
- **Absence of Provenance:** A flat tuple $(p, t)$ carries no ordering, ancestry, or derivation history explaining how the search arrived at $t$ from $p$.
- **Blind Combinatorial Blowup:** Appending $k$ additional axes multiplies cardinalities indiscriminately ($\prod_{i=1}^k |E_i|$), generating vast regions of dead states.

Embedding the same domain into $\mathcal{S} = H \times V$ with root $r = (0, [])$, horizontal spine nodes $(1, []), (2, []), (3, [])$, and an admissibility predicate $\mathcal{A}(s) \subseteq \mathrm{Sym}$ instantiates only causally valid vertical children: $(1, [\mathrm{S\tilde{a}o\ Paulo}])$, $(2, [\mathrm{San\ Francisco}])$, and $(3, [\mathrm{Berlin}])$. This preserves coordinate injectivity, unique immediate parentage, strict acyclicity, and natural sparsity without ad-hoc pruning `[AUTHORIAL HYPOTHESIS]`. Scaling to $m$-axis search matrices requires no additional axioms: each new axis simply appends one admissible symbol to $v \in \mathrm{List}(\mathrm{Sym})$.

### 1.2 Transition Operators, Determinism, and Structural Caveats
The state space is governed by two primary transition operators and a deterministic immediate-parent function:
- **Vertical Expansion:** $E_a(h, v) = (h, a :: v)$ prepends symbol $a \in \mathrm{Sym}$ to the local trajectory stack (equivalently appending in list-tail convention).
- **Horizontal Progression:** $H(h, v) = (h + 1, [])$ advances along the primary spine.
- **Immediate Parentage:**

$$\mathrm{parent}(h, v) = \begin{cases} \mathrm{some}\,(h, v') & \text{if } v = a :: v' \\ \mathrm{some}\,(h - 1, []) & \text{if } v = [] \land h > 0 \\ \mathrm{none} & \text{if } v = [] \land h = 0 \end{cases}$$

- **Determinism vs. Admissible Branching:** Determinism requires a single-valued transition function $\delta : \mathcal{S} \times A \to \mathcal{S}$ for each state-action pair, whereas branching arises from evaluating distinct admissible actions $\mathcal{A}(s) \subseteq A$, yielding $\mathrm{Children}(s) = \{\delta(s, a) : a \in \mathcal{A}(s)\}$. Multiple possible futures therefore do not imply mathematical indeterminism (`FP-06`) `[AUTHORIAL HYPOTHESIS]`.
- **Counter-Grounding Caveats:** Four boundaries prevent overclaiming:
  1. *Horizon-reset loss:* invoking $H(h, v) = (h + 1, [])$ when $v \neq []$ erases $v$ from the active coordinate; operational systems must restrict $H$ to spine states ($v = []$) or persist resolved trajectories to an immutable Write-Ahead Log (WAL) before advancing $h$.
  2. *Coordinate vs. semantic uniqueness:* distinct coordinates $(1, [a, b])$ and $(2, [a, b])$ may map to the same external entity under a semantic projection $\Phi : \mathcal{S} \to X$, requiring explicit deduplication at the $\Phi$-layer (`FP-05`).
  3. *Tree topology $\neq$ fractality:* recursive nesting does not establish metric self-similarity in the sense of Hutchinson (`FP-03`).
  4. *No universality claim:* hosting diverse growth mechanisms does not prove universal representability (`FP-07`).

## 2. Formal Lean 4 Kernel and Proof Compression

### 2.1 Central Ranking Measure and Verified Theorems (`L-001`..`L-007`)
Define the central natural-number ranking measure:

$$\mu(h, v) = h + |v|$$

where $|v|$ denotes list length. Over a fully parametric `State (Sym : Type)` with transitive-closure ancestry `inductive Ancestor`, the core structural invariants compiled cleanly (`exit 0`, ~1 s compile time, zero Mathlib, zero `sorryAx`, zero custom axioms) in Lean 4.37.1 on a Linux x86_64 verification host `[EMPIRICAL]` `[LEAN4-PROVED]`:
- **`L-001` (`ACGRF.state_ext`):** Extensional coordinate equality, $s_1 = s_2 \iff s_1.h = s_2.h \land s_1.v = s_2.v$ (axioms: `[propext]`) `[LEAN4-PROVED]`.
- **`L-002` (`ACGRF.child_depth`):** Vertical expansion increments rank by exactly one, $\mu(E_a(s)) = \mu(s) + 1$ (axioms: `[propext]`) `[LEAN4-PROVED]`.
- **`L-003` (`ACGRF.parent_child`):** Immediate parentage is the exact left-inverse of vertical expansion, $\mathrm{parent}(E_a(s)) = \mathrm{some}\,s$ (axioms: `[propext]`) `[LEAN4-PROVED]`.
- **`L-004` (`ACGRF.root_has_no_parent`):** $\mathrm{parent}(0, []) = \mathrm{none}$ (axioms: none) `[LEAN4-PROVED]`.
- **Central Compression Lemma (`ACGRF.parent_rank`):** Whenever $\mathrm{parent}(s) = \mathrm{some}\,p$, $\mu(p) + 1 = \mu(s)$ (axioms: `[propext, Classical.choice, Quot.sound]`) `[LEAN4-PROVED]`.
- **`L-005` (`ACGRF.no_cycles`):** Full transitive-closure acyclicity, $\forall s,\; \neg \mathrm{Ancestor}(s, s)$ (axioms: `[propext, Classical.choice, Quot.sound]`) `[LEAN4-PROVED]`.
- **`L-006` (`ACGRF.unique_parent` & `ACGRF.no_parent_is_root`):** Immediate ancestors are unique (axioms: none) and $(0, [])$ is the unique root (axioms: `[propext]`) `[LEAN4-PROVED]`.
- **`L-007` (`ACGRF.every_nonroot_reaches_root`):** By well-founded induction on $\mu(s) \in \mathbb{N}$, every non-root state reaches $(0, [])$ in exactly $\mu(s)$ parent steps (axioms: `[propext, Classical.choice, Quot.sound]`) `[LEAN4-PROVED]`.
- **Empirical Toolchain Finding:** Lean 4.37.1 rejects `variable {Σ : Type}` (`error: unexpected token 'Σ'`) because `Σ` is reserved notation for dependent sum (`Sigma`) types; executable Lean 4 code must use `Sym` or `α` `[EMPIRICAL]`.

### 2.2 Proof Compression Strategy
Rather than authoring hundreds of isolated proofs, **Proof Compression** concentrates structural reasoning into a minimal kernel of parametric lemmas whose composition implies entire theorem families—reducing both mathematical duplication and automated-verification context expenditure `[AUTHORIAL HYPOTHESIS]`. Empirically, `parent_rank` ($\mu(p) + 1 = \mu(s)$) collapsed transitive acyclicity (`L-005`), root uniqueness (`L-006`), and finite termination/connectivity (`L-007`) into concise zero-Mathlib proofs `[EMPIRICAL]`.

The compression stack organizes eight core engineering principles:
1. **Parametric Generalization:** Prove theorems over arbitrary `Sym : Type` and variable recurrences $N_{n+1} = b_n N_n$ rather than hard-coded alphabets (`Fin 26`) or fixed branching constants.
2. **Ranking Measures & Well-Founded Recursion:** Drive acyclicity, termination, and depth bounds from the single measure $\mu(h, v)$ and well-foundedness of `<` on $\mathbb{N}$ without artificial depth caps.
3. **Structural Induction:** Align proofs directly with inductive constructors (`List`, trees, transitive closures).
4. **Algebraic Decoupling:** Separate genealogical topology $\mathcal{G} = (\mathcal{S}, \mathrm{parent}, r)$ from growth or scoring dynamics $\mathcal{D} = (X, A, \delta)$ coupled via $\Phi : \mathcal{S} \to X$, proving generic invariant preservation $P(x) \land C(\delta) \implies P(\delta(x, a))$ once over monoids, semirings, matrices, and associative composition $(h \circ g) \circ f = h \circ (g \circ f)$.
5. **Bisimulation & Canonical Normalization:** Prove properties once on the cleanest representation and transport across bisimilar views (Cartesian coordinates, trees, path lists); apply idempotent normalizers $N(N(s)) = N(s)$ only under proven equivalences $s \sim t$.
6. **Layered Public Contracts:** Structure formalization as a module DAG (`Core -> Geometry -> Genealogy -> Invariants -> Counting -> Dynamics -> Composition`) exposing minimal public theorem signatures and `#print axioms` audits so downstream modules and agents never load internal proof bodies.
7. **Kernel-Checked Automation:** Delegate mechanical algebra to `simp`, `omega`, `ring`, `linarith`, and `aesop?` while keeping the Lean kernel as sole authority.
8. **Five-Phase Token-Economic Workflow:** Atomize proposition $\to$ query existing contracts $\to$ derive minimal proof $\to$ verify via `lean` (`#print axioms`, zero `sorryAx`) $\to$ freeze public contract.

## 3. Seven-Regime Taxonomy of Exponentiality (Regimes 1–6)

Treating "exponential growth" as a monolithic law obscures distinct generating mechanisms, asymptotic rates, and physical saturation limits. Linear ($a_n = a_0 + c n$), polynomial ($\Theta(n^k)$), exponential ($\Theta(b^n), b > 1$), and super-exponential ($n!$, $n^n$) classes must be strictly separated (`FP-04`). Six classical regimes precede our seventh Diamond-DAG regime:

### Regime 1: Pure Discrete & Continuous Compounding (Babylonian / Bernoulli)
Old Babylonian clay tablets (~1800 BCE) solved doubling times for compound grain interest; Jacob Bernoulli (1683) analyzed continuous compounding $\lim_{n \to \infty}(1 + 1/n)^n = e \approx 2.71828$:

$$N_{n+1} = b \cdot N_n \implies N_n = N_0 b^n \quad (b > 1), \qquad \frac{dN}{dt} = r N \implies N(t) = N_0 e^{rt}$$

*Counter-grounding:* Pure $b^n$ growth assumes an infinite reservoir of energy, capital, or compute; in any physical substrate it is transient and terminates in resource exhaustion.

### Regime 2: Additive-Recurrence Emergent Exponentiality (Pingala–Fibonacci)
Pingala (~200 BCE, *Chandaḥśāstra*) enumerated Sanskrit syllable meters via $F_n = F_{n-1} + F_{n-2}$ over 1,400 years before Fibonacci (*Liber Abaci*, 1202); de Moivre and Binet proved that purely additive two-step memory yields exponential asymptotics governed by the golden ratio $\varphi = (1 + \sqrt{5})/2 \approx 1.61803$:

$$F_n = \frac{\varphi^n - (-\varphi)^{-n}}{\sqrt{5}} = \Theta(\varphi^n)$$

*Counter-grounding:* Exponential scaling does not require multiplicative branching, yet $\varphi^n$ grows strictly slower than binary doubling ($2^n$) and still assumes zero decay of prior states.

### Regime 3: Logistic / Damped Exponentiality under Carrying Capacity (Verhulst–Richards)
Pierre-François Verhulst (1838), later generalized by Richards (1959), bounded Malthusian growth by a carrying capacity $K$:

$$\frac{dN}{dt} = r N \left(1 - \frac{N}{K}\right) \implies N(t) = \frac{K}{1 + \left(\frac{K - N_0}{N_0}\right) e^{-rt}}$$

*Counter-grounding:* Near $N \ll K$, growth mimics $e^{rt}$; as $N \to K$, the damping factor $(1 - N/K) \to 0$ forces a sigmoid plateau. Ignoring biological, token-quota, or API carrying capacities causes systemic burnout.

### Regime 4: Stochastic & Variable Branching Processes (Galton–Watson)
Formulated by Galton and Watson (1873) for variable or random offspring counts $b_i$:

$$N_n = \prod_{i=0}^{n-1} b_i, \qquad \mathbb{E}[N_n] = \mu^n, \qquad T_n = \sum_{i=0}^{n} b^i = \frac{b^{n+1} - 1}{b - 1} \quad (b \neq 1)$$

*Counter-grounding:* Branching processes exhibit a sharp phase transition at mean offspring $\mu = 1$: extinction occurs with probability $1$ for subcritical ($\mu < 1$) and critical ($\mu = 1$) regimes; sustained expansion occurs with non-zero probability only when $\mu > 1$.

### Regime 5: Computational Complexity Exponential Hierarchy (ETH / Factorial)
Impagliazzo, Paturi, and Zane (2001) formalized the Exponential Time Hypothesis (ETH), separating sub-exponential ($2^{o(n)}$), singly exponential (`E` $= 2^{O(n)}$, `EXP` $= 2^{n^{O(1)}}$), factorial ($n! \sim \sqrt{2\pi n}(n/e)^n$, Stirling 1730), and doubly exponential ($2^{2^n}$) regimes. *Counter-grounding:* Unpruned permutation or subset search in Cartesian spaces becomes intractable even at small $n$ ($20! \approx 2.43 \times 10^{18}$).

### Regime 6: Generalized & Self-Similar Scaling (Kohlrausch, Tsallis $q$-Exp, Hutchinson IFS)
Rudolf Kohlrausch (1854) introduced the stretched exponential $e^{-(t/\tau)^\beta}$ ($0 < \beta < 1$) for slow relaxation; Constantino Tsallis (1988) defined the $q$-exponential $e_q(x) = [1 + (1 - q)x]^{1/(1 - q)}$ bridging exponentials ($q \to 1$) and asymptotic power laws; Benoit Mandelbrot (1975) and John Hutchinson (1981) formalized geometric fractals as compact fixed points of finite contractive Iterated Function Systems (IFS) on complete metric spaces with scaling dimension $D = \ln N / \ln s$. *Counter-grounding:* Noisy finite logs frequently masquerade as power laws or fractals (`FP-03`, `FP-04`); metric contractivity must be proven rather than inferred from nested loops.

## 4. Regime 7: Bounded (Contained) Exponentiality in a Diamond DAG (`stg -> prx`)

Classical tree models assume permanently divergent branching. By contrast, deterministic software delivery pipelines, CI/CD promotion graphs, and multi-agent verification harnesses operate over a **Diamond Directed Acyclic Graph (Diamond DAG)** bounded between a source staging state (`stg`, layer $0$) and a canonical promoted state (`prx`, layer $k + 1$) across $k$ intermediate layers $L_1, \dots, L_k$ of widths $w_1, \dots, w_k$ `[AUTHORIAL HYPOTHESIS]`:

$$\mathrm{stg} \longrightarrow \{u_{1,1}, \dots, u_{1,w_1}\} \longrightarrow \dots \longrightarrow \{u_{k,1}, \dots, u_{k,w_k}\} \longrightarrow \mathrm{prx}$$

### 4.1 Internal Path Multiplication vs. External Canonical Join Collapse
1. **Uncontained Internal Path Multiplicity:** When each layer connects to admissible successors in the next layer, distinct execution trajectories from `stg` to `prx` multiply exponentially in depth $k$:
   $$|\Pi(\mathrm{stg} \to \mathrm{prx})| = \prod_{i=1}^{k} w_i \qquad \left(= w^k \text{ when } w_i = w\right)$$
2. **Contained Output Cardinality at `prx`:** Surviving trajectories filtered by deterministic oracles ($O_{\mathrm{det}} : \mathrm{State} \to \{0, 1\}$) pass through a **canonical equivalence join operator** $\mathcal{J}$ (e.g., content-addressed commit or verified artifact seal) at `prx`, collapsing external output cardinality to a single state:
   $$|\mathrm{States}(\mathrm{prx})| = \left|\mathcal{J}\big(\Pi(\mathrm{stg} \to \mathrm{prx})\big)\right| = 1 = O(1), \qquad \rho_{\mathrm{contain}} = \frac{|\Pi(\mathrm{stg} \to \mathrm{prx})|}{|\mathrm{States}(\mathrm{prx})|} = w^k$$

This separation resolves `FP-02` (path-vs-state conflation): internal search evaluates $w^k$ candidate fixes, contingencies, or fault-injection paths without polluting downstream ledgers or human review surfaces, which observe a single $O(1)$ verified promotion (`H1`) `[AUTHORIAL HYPOTHESIS]`.

### 4.2 Counter-Grounding on Diamond Containment
Three failure modes bound Regime 7 in practice:
- **Diamond Merge-Conflict Bottleneck:** If concurrent branches inside $L_1 \dots L_k$ mutate shared state without isolation or commutativity, joining at `prx` incurs $O(w^2)$ merge-conflict cost rather than $O(1)$ collapse; containment mandates ephemeral clean-room sandboxes paired with winner-take-all or commutative joins.
- **Hidden Verification Compute:** Collapsing output cardinality to $1$ still consumes $O(w^k)$ internal compute unless paired with early fail-fast pruning on zero-token local oracles before invoking expensive models or remote CI.
- **Correlated Failure:** Having $w^k$ paths converge on `prx` confers zero additional statistical confidence if all branches share a flawed upstream specification.

## 5. Operational Heuristics, Lean 4 Roadmap, and Target Rate Inversion

### 5.1 Operational Heuristics and Formal Proof Roadmap (`L-008`..`L-015`)
Three operational rules govern practical deployment `[AUTHORIAL HYPOTHESIS]`:
- **Cartesian Sparsity Pruning (Anchor + Freeze):** Freeze $m - 2$ axes, expand at most two active axes simultaneously, and enforce `WIP = 1` on external execution nodes.
- **Boundary Refraction & $\ge 10\times$ Dominance Gate:** Treat transitions from zero-token deterministic substrates (AST/Git/Lean 4) to high-cost substrates (LLMs, remote CI, human review) as high-index media interfaces, requiring $10 \cdot C_{\mathrm{anchor}} \le C_{\mathrm{baseline}}$ (validated via non-parametric bootstrap $\mathrm{CI}_{95\%}^{\mathrm{low}} \ge 10.0$).
- **Causal Ablation (`A_0` vs. `A_1`):** Benchmark bare-harness controls (`A_0`, measuring natural variance $\sigma^2_{A_0}$) against kernel-governed treatments (`A_1`, targeting variance collapse $\sigma^2_{A_1} \to 0$ on deterministic invariants across $N \ge 15$ fault-injected runs, `H2`) before external SOTA comparisons.
- **Lean 4 Extension Roadmap (`L-008`..`L-015`, zero-Mathlib core first):**
  - *Block 2 (`L-008`..`L-009`):* Exact path cardinality $|\Sigma^n| = |\Sigma|^n$, deduplicated state bounds, and Diamond DAG `stg -> prx` join collapse (`card (join paths) = 1`).
  - *Block 3 (`L-010`..`L-012`):* Multiplication-based `Dominates10x` transitivity ($10x \le y \land 10y \le z \implies 100x \le z$), variable branching, Fibonacci embedding ($\delta_F(a, b) = (b, a + b)$), Galton–Watson discrete finite bounds, and hybrid composition ($S_{n+1} = F_{m_n}(S_n, u_n)$).
  - *Block 4 (`L-013`..`L-014`):* Abstract structural self-similarity vs. metric IFS fractality.
  - *Block 5 (`L-015`):* Delimited representability classes (open conjecture).

### 5.2 Applied Expansion: Target Rate Inversion
Inverting $X_{t+1} = X_t(1 + r)$ fixes a target periodic growth rate $r > 0$ to derive the mandatory net increment $\Delta X_t = r \cdot X_t$ across three scale-invariant domains `[AUTHORIAL HYPOTHESIS]`:
- **Revenue ($R_t$):** $\Delta R_t = r_{\mathrm{rev}} R_t$ (e.g., at $r_{\mathrm{rev}} = 0.40$/month, scaling from $\$2{,}000$ requires $+\$800$ in Month 2 but $+\$4{,}302$ in Month 6), exposing the exact cycle where linear manual labor breaks and productization becomes mandatory.
- **Adopter Acquisition ($U_t$):** $\Delta U_t = r_{\mathrm{usr}} U_t$ reveals when 1-to-1 outreach must transition to supercritical distribution channels where each adopter recruits $\mu > 1$ peers in the Galton–Watson sense.
- **Verified Problem-Solving Throughput ($P_t$):** Under a hard biological ceiling (Verhulst carrying capacity $K_{\mathrm{bio}}$), sustaining $\Delta P_t = r_{\mathrm{prob}} P_t$ via raw hours is mathematically impossible; it succeeds only when each solved problem produces a reusable deterministic asset reducing marginal time-per-problem $\tau_t$ at least as fast as $P_t$ grows: $\tau_{t+1} \le \tau_t / (1 + r_{\mathrm{prob}})$.
- **Applied Counter-Grounding:** Guard against small-denominator illusions ($1 \to 2$ is $100\%$ but non-extrapolable), Goodhart's Law metric inflation (enforce external witness verification), and biological ruin from violating $K_{\mathrm{bio}}$.

## 6. Falsification Protocol, Bias Controls, and Closure Levels

Every counting claim must strictly separate five quantities: (1) states in a generation, (2) cumulative states, (3) possible paths, (4) actually visited states, and (5) distinct states after deduplication. All hypotheses are audited against seven mathematical false positives and nine bias controls `[AUTHORIAL HYPOTHESIS]`:

- **Mathematical False-Positive Ledger (`FP-01`..`FP-07`):**
  - `FP-01` (*Definitional Circularity*): embedding the claimed theorem inside object definitions.
  - `FP-02` (*Path-vs-State Conflation*): counting distinct paths reaching the same state as distinct states.
  - `FP-03` (*Recursion-vs-Fractality*): inferring metric self-similarity from raw recursion.
  - `FP-04` (*Growth-vs-Exponentiality*): claiming exponentiality without quantitative bounds or asymptotic rates.
  - `FP-05` (*Genealogical Duplicity*): distinct coordinates mapping to the same entity without an equality criterion.
  - `FP-06` (*Determinism-vs-Single-Future*): confusing deterministic transitions with single-branch futures.
  - `FP-07` (*Unproven Universality*): generalizing from selected embeddings to universal representability.
- **Bias Control Ledger (`BIAS-01`..`BIAS-09`):**
  - `BIAS-01` (*Confirmation*): actively construct counterexamples.
  - `BIAS-02` (*Parameter Selection*): freeze parameters prior to experiments.
  - `BIAS-03` (*Representation*): compare alternative encodings.
  - `BIAS-04` (*Scale*): test across multiple depths.
  - `BIAS-05` (*Comparison*): benchmark against equivalent conventional models.
  - `BIAS-06` (*Complexity*): account for representation and computational cost.
  - `BIAS-07` (*Generalization*): separate finite results from asymptotic or infinite claims.
  - `BIAS-08` (*Proof Audit*): inspect hypotheses, `#print axioms`, and dependency graphs.
  - `BIAS-09` (*Novelty*): survey prior literature before claiming originality.
- **Mandatory Negative Tests & Rejection Criteria:** Test every variant on degenerate cases ($b = 0$, $b = 1$, decreasing $b_i$, duplicate states, cyclic relations, finite depth, non-exponential additive recurrences, and zero-advantage exponential cases). Revise or reject if coordinate uniqueness fails, cycles enter a tree variant, claimed growth contradicts exact counting, or a claimed novel property reduces trivially to a known theorem.
- **Three Closure Levels:** *Level I (Structural Closure)*—compiled zero-`sorryAx` kernel (`L-001`..`L-007`, achieved `[LEAN4-PROVED]`); *Level II (Mathematical Closure)*—growth laws, embeddings, composition theorems, and counterexamples (open `[AUTHORIAL HYPOTHESIS]`); *Level III (Scientific Closure)*—literature positioning, non-trivial original theorem, and independent reproduction (open `[AUTHORIAL HYPOTHESIS]`).

## 7. References

1. Bernoulli, J. (1683). *Quaestiones nonnullae de usuris, cum solutione problematis de sorte alearum*. Acta Eruditorum.
2. Pingala (~200 BCE). *Chandaḥśāstra*; Fibonacci, L. (1202). *Liber Abaci*.
3. Verhulst, P.-F. (1838). *Notice sur la loi que la population suit dans son accroissement*. Corr. Math. Phys., 10, 113–121.
4. Richards, F. J. (1959). *A flexible growth function for empirical use*. J. Exp. Botany, 10(2), 290–301.
5. Galton, F., & Watson, H. W. (1873). *On the probability of the extinction of families*. J. Anthropol. Inst., 4, 138–144.
6. Kohlrausch, R. (1854). *Theorie des elektrischen Rückstandes in der Leidener Flasche*. Ann. Physik, 167(1), 56–82.
7. Mandelbrot, B. B. (1975). *Les Objets Fractals* (and *The Fractal Geometry of Nature*, 1982).
8. Hutchinson, J. E. (1981). *Fractals and self similarity*. Indiana Univ. Math. J., 30(5), 713–747.
9. Tsallis, C. (1988). *Possible generalization of Boltzmann–Gibbs statistics*. J. Stat. Phys., 52(1–2), 479–487.
10. Impagliazzo, R., Paturi, R., & Zane, F. (2001). *Which problems have strongly exponential complexity?* J. Comput. Syst. Sci., 63(4), 512–530.
11. Knuth, D. E., Graham, R. L., & Patashnik, O. (1994). *Concrete Mathematics* (2nd ed.). Addison-Wesley.
12. West, G. (2017). *Scale: The Universal Laws of Growth, Innovation, Sustainability, and the Pace of Life*. Penguin Press.
13. de Moura, L., & Ullrich, S. (2021). *The Lean 4 Theorem Prover and Programming Language*. CADE-28, LNCS 12699, 625–635.
