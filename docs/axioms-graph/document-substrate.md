# Document Substrate & Formatting Hygiene Axiom

> Scope: Mechanical document substrate laws governing Line-1 `# H1`, Zero-Table Markdown, strict `kebab-case` naming, the `19`-key flat-YAML footer Backmatter allowlist, open-standard `SKILL.md` bindings, English-only authoring, and fail-closed ingestion hygiene.

## 1. Line-1 `# H1`, Strict English & Naming Schema

- **Line-1 `# H1` Invariant:** Every `.md` file across root docs, `spec/`, `constitution/` (including every `SKILL.md`), and `docs/` MUST open on **Line 1** with `# <Title>`. YAML frontmatter (`---`) on Line 1 is strictly prohibited so terminal viewers, mobile readers, and deterministic parsers see the canonical heading immediately with zero metadata noise.
- **100% English-Only Substrate:** All directories, filenames, identifiers, headings, prose, code comments, commit messages, and Backmatter values MUST be authored strictly in English regardless of operator prompt language.
- **Strict `kebab-case` Filename Law:** All Markdown files and skill directories use lowercase `kebab-case` (`a-z`, `0-9`, `-`) with zero spaces, zero numeric prefixes, and zero version suffixes (such as `-v1.3`). Only three structural exceptions exist:
  - Sequential architectural decision records under `docs/adr/` (`0001-unified-root-topology.md`).
  - Uppercase `SKILL.md` entrypoints inside `kebab-case` skill directories (e.g., `constitution/infometria/adr/SKILL.md`).
  - Isomorphic odometer files inside `execution-graph/v<a>/a.b/` (`a-stg.md`, `a.b-stg.md`, `a.b.c-stg.md`, `a.b.c.d-{stg,prx}.md`).

## 2. Zero-Table Markdown & Readable Body Anatomy

- **Zero Markdown Tables Outside Fenced Code Blocks:** GFM pipe tables, borderless pipe grids, HTML table elements, and ASCII box grids are strictly forbidden outside fenced code blocks. Tables break narrow terminals, degrade mobile legibility, and disrupt spoken/TTS review.
- **Approved Structural Primitives:** Express structured data using bold-labeled flat bullet lists, numbered procedural steps, fenced `text`/`yaml`/`sh` code blocks, and directory trees (`├──`, `└──`).
- **Zero Stubs or Placeholders:** Operational prose MUST contain zero `TBD`, `TODO`, or `FIXME` evasion stubs. Meta-variables (`<slug>`, `<version>`) are permitted strictly inside normative syntax templates and fenced code blocks.
- **Open-Standard `## Skill Binding` Block:** Every executable `SKILL.md` under `constitution/infometria/` and `constitution/engagement/` MUST follow its immediate `> Scope:` callout with a fenced `yaml` `## Skill Binding` block declaring `trigger`, `galdra_primitives` (read-only only inside `critic/` and `sec/`), `cognitive_scope`, and `exit_gate`.

## 3. Footer Backmatter Contract (`19`-Key Flat-YAML Allowlist)

Every `.md` document under `constitution/`, `spec/`, and `docs/` (and root governance hubs `ARCHITECTURE.md` and `AGENTS.md`) MUST terminate cleanly with a single fenced `yaml` block wrapped between opening `meta:start` and closing `meta:end` HTML comment sentinels (as demonstrated at the footer of this file):

```yaml
id: UNIQUE-UPPER-KEBAB-ID
title: "Exact H1 Title"
node_type: hub
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "constitution/axioms/document-substrate.md"
depends_on: []
status: active
```

- **Strict Flat-YAML Grammar:** Permits ONLY top-level `key: scalar` pairs (`17` scalar keys) and `2` flat string-list keys (`governed_by`, `depends_on` using `  - "value"` lines or `[]`). Zero inline `#` comments inside the `yaml` block, zero duplicate keys, zero unknown keys, zero nested maps, zero multiline `|`/`>` blocks, and zero YAML `&`/`*` anchors.
- **Exact Title Parity & Unique ID:** `title:` MUST match the Line-1 `# H1` text character-for-character, and `id:` MUST be globally unique in `UPPER-KEBAB-CASE`.
- **Closed Enums (`4` Keys) & Strict UTC Timestamps:**
  - `node_type`: `hub | leaf | adr | spec | release | stg | prx` (`release` reserved exclusively for grandfathered historical archives).
  - `layer`: `infometria | estratografia | praxiology`.
  - `mutability`: `living | frozen | sealed`.
  - `status`: `draft | pending-audit | active | superseded | deprecated`.
  - `created_at_utc`, `updated_at_utc`: strict ISO-8601 UTC (`YYYY-MM-DDTHH:MM:SSZ`).
- **Core Required Keys (`8` Scalar Keys):** `id`, `title`, `node_type`, `layer`, `mutability`, `domain`, `created_at_utc`, `status`.
- **Optional Context Keys (`11` Keys — `9` Scalar + `2` Flat Lists):** `updated_at_utc`, `fixes`, `parent`, `governed_by` (list), `depends_on` (list), `plan_ref`, `metric_ref`, `commit_anchor`, `tag_anchor`, `supersedes`, `superseded_by`.

## 4. Fail-Closed Drop-Zone Ingestion & Sync Hygiene

- **EOF Routing Sentinel (`ingest:target`):** Externally authored drafts staged for automated ingestion MAY append a single final line after the closing `meta:end` sentinel (`0` or `1` blank line permitted): `<!-- ingest:target=<relative-or-confined-path> -->`.
- **Kernel-Confined Atomic Write:** Ingesters confine destination paths with `os.OpenRoot(--root)`, reject browser duplicate suffixes (` (1).md`), path traversal (`..`), symlink escapes, and malformed Backmatter, strip the EOF sentinel cleanly so the persisted file ends at the closing `meta:end` sentinel followed by `\n`, and commit via POSIX `write-fsync-rename`.
- **Mirror Hygiene (`.stignore`):** Synced engineering directories MUST exclude `**/.git`, temporary transfer files (`*.tmp`, `*.part`, `*.swp`), and workspace UI cache noise while never corrupting repository working trees.

<!-- meta:start -->
```yaml
id: GALDRA-AXIOM-DOCUMENT-SUBSTRATE
title: "Document Substrate & Formatting Hygiene Axiom"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
status: active
```
<!-- meta:end -->
