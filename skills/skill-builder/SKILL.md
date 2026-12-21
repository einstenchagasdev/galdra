---
name: skill-builder
description: >-
  Fixed-point meta-engineering skill for authoring, validating, and packaging
  modular behavioral skills (SKILL.md) compatible with both Galdra Graph
  Engineering and Antigravity Progressive Disclosure. Use when creating,
  refactoring, or auditing any skill under skills/ or preparing plugin.json
  and skills.json harness manifests.
---

# Skill Builder — Fixed-Point Behavioral Skill Authoring Protocol

> Scope: Single fixed-point skill governing behavioral software (`skills/<name>/SKILL.md`), unifying Antigravity builtin Progressive Disclosure and modular directory anatomy with Galdra's trigger uniqueness, context budget, evals, Official-Sources-Only WebSearch, and `1 Meta : 1 Real` lock.

## 1. Modular Skill Package Anatomy (Antigravity-Native)

Every behavioral skill resides in its own hyphenated lowercase directory under `skills/`:

```text
skills/<skill-name>/
├── SKILL.md          # Required: concise procedure starting with YAML frontmatter (name + description)
├── references/       # Optional: bulky reference docs loaded on demand (Progressive Disclosure)
├── scripts/          # Optional: deterministic helper scripts linked via relative paths
├── examples/         # Optional: concrete reference outputs
└── resources/        # Optional: templates or static assets
```

## 2. Frontmatter & Progressive Disclosure Contract

- **Line-1 YAML Frontmatter:** Every new or migrated `SKILL.md` MUST open on Line 1 with `---` YAML frontmatter containing:
  - `name`: globally unique lowercase hyphenated identifier (`^[a-z0-9]+(-[a-z0-9]+)*$`) matching its parent directory name.
  - `description`: written in **third person**, stating concretely **what** the skill does and **when** the agent must activate it (the sole signal read before Progressive Disclosure loads the body).
- **Zero Generic Knowledge Duplication:** Never teach the agent general programming habits it already knows; include only procedures, invariants, and verification steps unique to the workflow.
- **Concrete Validation Steps:** Every procedural phase MUST specify an objective verification check (command exit code, digest match, or log assertion).

## 3. Galdra Meta-Engineering Controls & Harness Packaging

- **Trigger Uniqueness & Context Budget:** Zero trigger collisions across sibling skills; keep `SKILL.md` concise (`<= 180` lines target) and offload dense detail into `references/`.
- **Positive & Negative Evals:** Every skill MUST survive at least one positive activation case and one negative non-activation case before moving from `draft` to `active`.
- **Official-Sources-Only WebSearch Law:** Active websearch during skill synthesis is restricted strictly to official corporate engineering docs, international standards (ISO/IEC/IEEE/IETF/NIST/OpenSSF), and peer-reviewed academic papers — generic SEO blogs and forums are prohibited as primary authority.
- **1 Meta : 1 Real Lock:** Never author two consecutive meta-skills without validating the first on a real downstream artifact.
- **Native Harness Registration:** Package decoupled skill bundles for Antigravity via `plugin.json` / `skills.json` / `hooks.json` (installed via `scripts/install.sh` under `~/.local/share/galdra/skills/` with `realpath` deduplication) so clean `agy` instances discover Galdra automatically without copying `skills/` into child repositories.
