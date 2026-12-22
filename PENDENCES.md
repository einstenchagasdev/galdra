# Galdra — Open Problems & Technical Debt Ledger (`PENDENCES.md`)

> Living operational problem backlog. Each item represents a concrete unresolved problem or technical debt. Once an item is solved and merged, remove it deterministically with `galdra pendences done <ID>`.

- **P-01** | Restore `galdra rec wfull` (plus `ls`, `org`, `user`, `w0..w5`, `full`) introducing `internal/gh/` and `internal/md/` at point of use (`1.2.0.3`, ADR 0002).
- **P-02** | Restore `galdra hrc wfull` (plus `w0..w5`, `full`) reusing `internal/gh/` and `internal/md/` invariants (`1.2.0.4`, ADR 0003).
- **P-03** | Restore `galdra eng wfull` (plus `clone`, `fork`, `commit`, `submit`, `inf`, `status`, `issue`, `pr`, `release`, `internal/draft/`) and top-level `galdra full <enterprise>/<project>` orchestrator (`1.2.0.5`).
- **P-04** | Apply ADR 0003 categorical package grouping under `internal/` (`control/`, `pipeline/`, `substrate/`) as soon as flat package count exceeds 12.
- **P-05** | Upgrade `galdra ci` and `galdra cd` to read `.github/workflows/` and `.githooks/` declaratively as algorithmic substrates (inspired by `palantir/godel` and `palantir/policy-bot`) and launch an interactive configuration session for child systems.
- **P-06** | Refactor and expand the test suite around target-selection workflows, live agentic flows, and end-to-end Galdra command flows proving each command actually resolves the real-world problem it claims to solve.
- **P-07** | Implement an automated Command-to-Skill Synchronization Gate ensuring that whenever a CLI command is validated or upgraded, every `skills/**/SKILL.md` that benefits from it is audited and updated in lockstep.
- **P-08** | Support universal `-h` and `--help` flags (`exit 0`) on root and every subcommand (aligned with `cli/cli`, `buf`, HashiCorp, and `clig.dev` standards) alongside `galdra help [command] [--json]`.
- **P-09** | Add an optional actionable `hint` field to `diag.Error` JSON payloads so agents and operators receive immediate deterministic recovery commands on `exit 2` contract violations.
- **P-10** | Resume **Nephele** child-system fabrication once Galdra `v1.2.0` pipeline commands are merged and released.
- **P-11** | Locate and canonically ingest the remaining authorial papers (*mathematical troubleshooting* and *prismatic effect*) into `docs/axioms-graph/` with strict `[EMPIRICAL]` vs `[AUTHORIAL HYPOTHESIS]` tagging.
