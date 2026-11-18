# Conventional Commits Skill (`v1.0.0-beta.2`)

This module packages the Conventional Commits `v1.0.0-beta.2` specification as a local agent skill so autonomous coding sessions validate Git commit headers, scopes, breaking-change footers, and SemVer version transitions (`PATCH`, `MINOR`, `MAJOR`) offline without network fetches.

```
conventional-commits/
├── SKILL.md            # Complete Conventional Commits v1.0.0-beta.2 specification
├── README.md           # Integration setup, symlink layout, and verification commands
└── scripts/
    └── verify.sh       # Specification parity and grammar validation test suite
```

---

## 1. Operational Invariants

All repository commits and automated release pipelines governed by this skill enforce four structural rules:

1. **Header Prefix Grammar:** Every commit header begins with `<type>[optional (scope)]: <description>`, where `<type>` is an ASCII noun (`feat`, `fix`, `docs`, `build`, `refactor`, `perf`, `test`, `chore`) followed immediately by an optional parenthesized scope, a colon, a single space, and a non-empty summary.
2. **Blank-Line Paragraph Separation:** Any commit body or footer block starts exactly one blank line after the preceding section. Multi-line text joined directly to line 2 without an intervening blank line fails structural validation.
3. **Explicit Breaking-Change Prefix:** API-breaking changes begin the body or footer section with uppercase `BREAKING CHANGE: ` followed by a concrete migration description, triggering a `MAJOR` SemVer increment regardless of commit type.
4. **Deterministic SemVer Translation:** Commits of type `fix` map to `PATCH` releases (`0.0.x`), commits of type `feat` map to `MINOR` releases (`0.x.0`), and commits carrying `BREAKING CHANGE: ` map to `MAJOR` releases (`x.0.0`).

---

## 2. Agent Configuration and Symlink Installation

Link the repository directory into your global Antigravity configuration (`~/.gemini/config/skills/`) and Kiro skill directories (`~/.kiro/skills/`, `.kiro/skills/`):

```bash
# Link into global Antigravity skills directory
ln -sfn "$(pwd)/conventional-commits" "${HOME}/.gemini/config/skills/conventional-commits"

# Sync Kiro global and workspace skill links
bash kiro-agent/install.sh
```

Reference the skill inside `GEMINI.md` or `AGENTS.md` to enforce offline commit validation:

```markdown
- **Git Discipline**: Never bypass pre-commit hooks with `--no-verify`. Git commit messages MUST follow Conventional Commits v1.0.0-beta.2 (`skills/conventional-commits/SKILL.md`).
```

---

## 3. Verification and Quality Gating

Run the verification script and stylometric quality gate from the repository root:

```bash
# Validate specification completeness, SKILL.md examples, and positive/negative grammar controls
bash conventional-commits/scripts/verify.sh

# Audit documentation against the strict RFC stylometric profile
writing/scripts/quality_gate.sh conventional-commits/SKILL.md conventional-commits/README.md --profile rfc --level strict
```
