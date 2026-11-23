# Conventional Commits Skill (`v1.0.0-beta.2` & Atomic Hygiene)

This module packages the Conventional Commits `v1.0.0-beta.2` specification alongside atomic commit-craft rules so autonomous coding sessions stage single-concern commits and validate Git headers, line wrapping, motivation bodies, breaking-change footers, and SemVer version transitions (`PATCH`, `MINOR`, `MAJOR`) offline without network fetches.

```
conventional-commits/
├── SKILL.md            # Conventional Commits v1.0.0-beta.2 spec and commit-craft invariants
├── README.md           # Integration setup, symlink layout, and verification commands
└── scripts/
    └── verify.sh       # Specification parity, hygiene, and grammar test suite (10/10 checks)
```

---

## 1. Operational Invariants

All repository commits and automated release pipelines governed by this skill enforce six structural and stylistic rules:

1. **Atomic Single-Concern Commits:** Each commit addresses one logical change (isolating bug fixes, features, and formatting refactors) so `git revert` and `git bisect` operate cleanly without side effects.
2. **Header Prefix, Mood, and Length (`<= 50` Target, `<= 72` Max):** Every header matches `<type>[optional (scope)]: <description>` within 50 characters where practical (72-character hard ceiling), written in lowercase imperative mood (`add`, `patch`, `remove`, never `added` or `adding`) without a trailing period or vague filler (`fix stuff`, `wip`).
3. **Blank-Line Paragraph Separation:** Any commit body or footer block starts one blank line after the preceding section. Multi-line text joined directly to line 2 without an intervening blank line fails structural validation.
4. **72-Character Body Wrapping and *What*/*Why* Focus:** Body and footer prose lines wrap at 72 columns (`git log` adds 4 spaces of indentation) and explain problem motivation, root cause, and architectural trade-offs rather than restating line-level `git diff` mechanics.
5. **Explicit Breaking-Change Prefix:** API-breaking changes begin the body or footer section with uppercase `BREAKING CHANGE: ` followed by a concrete migration description, triggering a `MAJOR` SemVer increment regardless of commit type.
6. **Deterministic SemVer Translation:** Commits of type `fix` map to `PATCH` releases (`0.0.x`), commits of type `feat` map to `MINOR` releases (`0.x.0`), and commits carrying `BREAKING CHANGE: ` map to `MAJOR` releases (`x.0.0`).

---

## 2. Global Installation and Agent Rule Configuration

Install all repository skills globally into `~/.gemini/config/skills/` and `~/.kiro/skills/` via `make`:

```bash
# Install skills globally into ~/.gemini/config/skills/ and ~/.kiro/
make install
```

Add this mandatory activation rule to `~/.gemini/GEMINI.md` or `AGENTS.md`:

```markdown
- **Git Discipline & Commit Craft (Mandatory Skill Activation)**: Activate and strictly adhere to `~/.gemini/config/skills/conventional-commits/SKILL.md` whenever staging changes or composing Git commits, tags, or changelogs. Keep commits atomic, format headers as `<type>[scope]: <description>` (`<= 50` target, `<= 72` max, imperative mood, no trailing period), wrap body lines at 72 characters explaining *what* and *why*, and never bypass hooks with `--no-verify` or `-n`.
```

---

## 3. Verification and Quality Gating

Run the verification script and stylometric quality gate from the repository root:

```bash
# Validate specification completeness, SKILL.md examples, and grammar/hygiene controls (10/10 checks)
bash conventional-commits/scripts/verify.sh

# Audit documentation against the strict RFC stylometric profile
writing/scripts/quality_gate.sh conventional-commits/SKILL.md conventional-commits/README.md --profile rfc --level strict
```
