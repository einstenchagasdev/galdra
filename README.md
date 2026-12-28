# Galdra

**Code generation has already collapsed toward zero marginal cost. The real frontier is no longer generating code faster—it is bending stochastic AI chaos into deterministic, mathematically verified engineering.**

**Galdra** is one of the first closed deterministic harnesses engineered for **agentic Forward Deployed Engineering (FDE)**. Rather than treating frontier LLMs as unconstrained autocomplete that multiplies entropy and self-certifies broken work, Galdra locks autonomous coding agents inside applied mathematics, linear optimization, causal ablation, trust-first codebase rooting, and adversarial verification so efficiency compounds safely instead of rotting.

> *"Not death, but transcendence. Not demolition, but rooting. Bit by bit, against chaos, with logic as the ground."* — [Manifesto V](manifest/V.md)

## The Contrarian Premise

Most AI developer tools compete on mimetic speed: longer prompts, looser loops, and higher code volume that shift hidden review and maintenance debt onto humans. Galdra starts from the opposite premise—**software evolution is a thermodynamic battle against entropy**, and technological transcendence emerges only when stochastic variance is contained by closed mathematical and adversarial invariants.

## The Closed Four-Pillar System

- **Chameleon (`/chameleon`) — Pre-Contract Trust Engineering and Rooting:** You never walk into a living enterprise or open-source codebase preaching a rewrite. Chameleon extracts the target's exact computational and interpersonal genome inside an air-gapped workspace (`Output B`), adapts verbatim to host CI, idioms, and abstraction ceilings, ships surgical fixes on pain maintainers already recognize, and earns explicit legal Authority to Operate before proposing structural change.
- **Singularity (`/singularity` and `/meta-plan`) — Causal Ablation and Mathematical Convergence:** Once authorized, Singularity freezes the untouched pure baseline $A(x)$ as an incorruptible control on `(x_dev, x_holdout)` and enforces strict causal mutation order—**Subtract ($\Delta^-$) precedes Substitute ($\Delta^{\leftrightarrow}$) precedes Add ($\Delta^+$)**—across nested anti-regression Pareto cones. Winning hypotheses ($x^*$) are selected by falsifiable holdout oracles, linear programming / Simplex trade-offs, and Rolling-Horizon `/meta-plan` rather than additive intuition.
- **Formal and Adversarial Containment (Zero Self-Certification):** Every critical behavioral constraint is paired with an independent mechanical sensor. Galdra couples a non-tautological **Lean 4.37.1** proof kernel (`proofs/GaldraCore.lean`, zero `sorryAx`) to sub-50ms Go differential and mutation oracles, blocks `44/44` clean-room adversarial Docker red-team probes (anti-dilution `sorry` injection, fake merges, OPSEC leaks, cross-boundary escapes), enforces two-boundary human sovereign approval keys, and separates **Builder != Read-Only Critic != Sec**.
- **Transcendence as Anti-Entropy (`manifest/` and `research/`):** Five foundational cantos ([I](manifest/I.md) · [II](manifest/II.md) · [III](manifest/III.md) · [IV](manifest/IV.md) · [V](manifest/V.md)) anchor the philosophy of rooting over demolition, paired with six empirical and mathematical monographs in [research/](research/README.md) covering bounded Cartesian-Genealogical exponentiality, Probabilistic Contingency Chains (`PCC`), asymptotic complexity oracles, resolution economics, Singularity FDE operators, and FDE trust models.

## Reading Map

- **Philosophy of Safe Transcendence:** [manifest/I.md](manifest/I.md) through [manifest/V.md](manifest/V.md)
- **Empirical and Mathematical Monographs:** [research/README.md](research/README.md)
- **Living System Map (Revision 15):** [ARCHITECTURE.md](ARCHITECTURE.md)
- **Agent Operational Entrypoint:** [AGENTS.md](AGENTS.md)
- **Causal Architecture Decisions and Specs:** [docs/adr-graph/](docs/adr-graph/) and [docs/spec-graph/](docs/spec-graph/)
- **Live Strategic Radar:** [stg-prx-graphs/goals.md](stg-prx-graphs/goals.md)

## Implementation Substrate

The philosophy above runs as audited steel rather than prose:

- **Zero-Dependency Static Go Microkernel:** `CGO_ENABLED=0`, zero external modules in `go.mod`, 10 flat packages under `internal/`, deterministic POSIX exit triad (`0` JSON `stdout`, `1` runtime fault, `2` contract denial), and reproducible double-build SHA-256 verification.
- **Decoupled Open-Standard Skill Constitution:** `29` progressive-disclosure Markdown skills under `skills/` and causal graphs under `docs/` shipped alongside—never embedded into—the compiled binary, remaining agnostic across AI coding harnesses.
- **Local == CI Supply-Chain Parity:** SHA-40 pinned GitHub Actions, native Go hooks, `actionlint` and pedantic `zizmor` security gates, and clean-room adversarial Docker verification (`scripts/`).

```sh
git config core.hooksPath .githooks
make verify
```

## License

Released under the [MIT License](LICENSE). Copyright (c) 2026 Brontesia Studio.
