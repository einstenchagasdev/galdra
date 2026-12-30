# Galdra

This project is not a product. To be honest, I am not building it to help anyone. I am building it because I realized that development knowledge means almost nothing without a tool capable of making high-level implementations **idempotent**.

Code, in its essence, is a pure fruit of mathematics. Many important thinkers who walked the earth spoke of math as something sacred, capable of revealing a divine reality. The religious aspect does not matter here. What I see is that mathematics is a symbolic path that, with the right methods, lets us see truth even beyond our own perceptions.

Today, high-level AI algorithms run most of the time like a cold, chaotic monster, repeating risks that we are already tired of seeing out there. Basic code has become trivial. The real frontier is turning stochastic AI chaos into deterministic, mathematically verified engineering through a point of **Singularity**: attacking the roots to reach the optimal point ($x^*$) of a solution, aiming not for linear growth, but for an **exponential** one.

**Galdra** is a closed, deterministic harness for **agentic Forward Deployed Engineering (FDE)**. Instead of letting coding agents self-certify broken work, it anchors execution in applied mathematics, linear optimization, causal ablation, codebase rooting, and adversarial verification.

> *"Not death, but transcendence. Not demolition, but rooting. Bit by bit, against chaos, with logic as the ground."* - [Manifesto V](manifest/V.md)

## Core Mechanics

### Act 1: Chameleon (`/chameleon`)

In a common FDE operation, this is almost always the first step. For us, it is the materialization of why you run rich recon on a target: to adapt bit by bit to them.

The problem it solves is obvious. There is no point solving a problem the target does not care about, or even worse, solving it outside the target's language and rules. Running `/chameleon` in a CLI chat triggers the essential skills through a professional chain of intelligence and CI/CD adaptation inside an air-gapped workspace.

That is not cosmetic at all. You need to master the engineering of trust to get closer and speak with a target with zero friction.

Here the system establishes its main nature: solving problems in the best way possible, separated clearly between problems that benefit myself and problems that benefit a third party. Chameleon is the exact intelligence step where, by delivering real value, speaking the same language, and solving the problem that matters most to the target, you open the door to Act 2.

### Act 2: The Singularity (`/singularity`)

*(CLI chat command, currently guaranteed only for Antigravity CLI / `agy`)*

Once trust is earned and you have real authority to operate, you stop adapting to the target's friction and start transforming the system from its roots.

Most engineering efforts fail here because they jump straight into adding new layers on top of old chaos. Singularity takes the opposite path. First, it freezes the untouched baseline $A(x)$ so every change is judged against reality, never against optimism. Then it forces change through a strict causal order: **Subtract ($\Delta^-$)** excess and noise first, **Substitute ($\Delta^{\leftrightarrow}$)** weak mechanisms for stronger ones second, and only then **Add ($\Delta^+$)** what genuinely multiplies value.

Every hypothesis has to survive holdout verification, linear optimization trade-offs, and anti-regression boundaries until the system converges on the optimal point ($x^*$). Paired with `/meta-plan`, it keeps execution locked on the real bottleneck instead of drifting into endless planning.

## The Stack Behind the Method

A philosophy written only in text breaks the moment a model gets lazy or a deadline gets tight. An AI should never be the judge of its own work, so Galdra grounds its rules in deterministic code and formal proofs:

- **Static Go Microkernel:** Built with `CGO_ENABLED=0` and zero external dependencies in `go.mod`. It enforces contracts, native hooks, deterministic POSIX exit codes, and reproducible builds so your local environment and CI run under the exact same rules (`Local == CI`).
- **Lean 4 Formal Proofs:** Core invariants live in a non-tautological Lean 4 kernel (`proofs/GaldraCore.lean`, zero `sorryAx`) wired to fast Go differential checks, keeping critical guarantees mathematically proven rather than taken on faith.
- **Adversarial Verification & Separation of Powers:** Clean-room Docker red-team checks test the harness against proof tampering, fake merges, OPSEC leaks, and boundary escapes. Execution stays strictly divided (**Builder != Read-Only Critic != Sec**), with explicit human approval gates wherever actions become irreversible.
- **Decoupled Skills & Supply-Chain Discipline:** Markdown skills (`skills/`) live outside the compiled binary so the workflow stays portable across AI coding harnesses, backed by SHA-40 pinned GitHub Actions, `actionlint`, and strict `zizmor` security gates.

## Reading Map

- **Manifesto:** [manifest/I.md](manifest/I.md) through [manifest/V.md](manifest/V.md)
- **Research Monographs:** [research/README.md](research/README.md)
- **System Architecture:** [ARCHITECTURE.md](ARCHITECTURE.md)
- **Agent Entrypoint:** [AGENTS.md](AGENTS.md)
- **ADRs and Specifications:** [docs/adr-graph/](docs/adr-graph/) and [docs/spec-graph/](docs/spec-graph/)
- **Strategic Goals:** [stg-prx-graphs/goals.md](stg-prx-graphs/goals.md)

## Verification

```sh
git config core.hooksPath .githooks
make verify
```

## License

Released under the [MIT License](LICENSE). Copyright (c) 2026 Brontesia Studio.
