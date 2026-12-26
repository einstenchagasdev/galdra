# Galdra

Galdra is a deterministic AI engineering harness combining a zero-dependency static Go CLI binary with a decoupled, open-standard normative constitution. It enforces epistemic governance, fail-closed process diagnostics, and mechanical repository invariants across human engineers and autonomous coding agents without coupling governance prose to any proprietary AI vendor or runtime.

## Engineering Overview

Modern agentic engineering fails when specifications drift from disk state, agents self-certify their own edits, and toolchains accumulate fragile runtime dependencies. Galdra addresses these failure modes through four architectural guarantees:

- **Zero-Dependency Static Go Binary:** Built with `CGO_ENABLED=0` and zero third-party modules in `go.mod`, delivering fast cold starts, auditable supply-chain integrity, and reproducible cross-platform artifacts.
- **Decoupled Constitution and Binary:** Normative engineering protocols live as open-standard Markdown skills under `skills/` and graphs under `docs/`, shipping alongside the binary in release bundles rather than being embedded inside Go source packages.
- **Fail-Closed Diagnostics and Single-Registry CLI:** Every CLI verb and flag derives from a single declarative registry in `internal/cli` (`Help == Dispatch`), emitting clean JSON on `stdout` (`exit 0`), runtime infrastructure faults on `stderr` (`exit 1`), and deterministic contract or policy denials on `stderr` (`exit 2`).
- **Mechanical Invariant Enforcement (Local == CI):** Deterministic shell and Go gates (`scripts/check-invariants.sh`, `Makefile`, `.githooks/pre-commit`, and `.github/workflows/ci.yml`) enforce structural, documentation, and immutability invariants at zero LLM token cost.

## Repository Structure

```text
galdra/
├── README.md
├── ARCHITECTURE.md
├── AGENTS.md
├── SECURITY.md
├── CHANGELOG.md
├── LICENSE
├── Makefile
├── go.mod
├── cmd/galdra/          # Sole CLI entrypoint and exit-code translation boundary
├── internal/            # 10 flat stdlib-Go packages (cli, diag, engine, gitx, guard, hook, interpreter, pr, substrate, updater)
├── proofs/              # Lean 4.37.1 formal proof kernel (GaldraCore.lean)
├── manifest/            # Foundational literary manifesto (I.md through V.md)
├── research/            # Curated English theoretical & systems monographs
├── scripts/             # Zero-token invariant checks, installer & Docker red-team
├── docs/                # Axioms, orthogonal technical specs & causal ADR graph
├── skills/              # Open-standard SKILL.md behavioral library
└── stg-prx-graphs/      # Strategic radar (goals.md) & versioned -stg/-prx receipts
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the complete Revision 12 system map, hard subsystem boundaries, and fallback contingencies, [AGENTS.md](AGENTS.md) for the operational entrypoint used by coding agents, and [manifest/](manifest/I.md) ([I](manifest/I.md) · [II](manifest/II.md) · [III](manifest/III.md) · [IV](manifest/IV.md) · [V](manifest/V.md)) for the foundational manifesto.

## Local Verification

Run the local verification suite to enforce formatting, static analysis, race-checked unit tests, and repository invariants:

```sh
make verify
```

Enable local pre-commit parity hooks:

```sh
git config core.hooksPath .githooks
```

## Epistemic Lexicon & Etymology

Galdra organizes engineering knowledge into four orthogonal epistemic domains grounded in systems-engineering first principles. Standard industry equivalents are listed first, followed by the internal taxonomic term used across `docs/` and `skills/`:

- **Architecture & Specifications (`infometria`):** Timeless, present-tense system maps, requirements, specifications, and architectural decisions.
- **Strategy & Contracts (`estratografia`):** Pre-execution strategic radars, epoch constitutions, minor hypotheses, and frozen step contracts (`-stg`).
- **Execution & Receipts (`praxiology`):** Empirical implementation runs, branching and release gates, verification evidence, and immutable execution receipts (`-prx`).
- **Independent Audit (`critic` & `sec`):** Physically isolated read-only reviewers enforcing blocking-only verdicts (`critic`) and periodic supply-chain and trust-boundary security audits (`sec`).

## License

Released under the [MIT License](LICENSE). Copyright (c) 2026 Brontesia Studio.
