---
name: conventional-commits
description: >-
  Enforces Conventional Commits v1.0.0-beta.2 and atomic Git commit discipline.
  Use whenever staging changes, composing, formatting, checking, or validating
  Git commit messages, splitting multi-concern commits, determining SemVer
  version bumps, or generating changelogs.
---

# Conventional Commits 1.0.0-beta.2 and Atomic Commit Discipline

## Summary

The Conventional Commits specification is a lightweight convention on top of commit messages. It provides an easy set of rules for creating an explicit commit history, which makes it easier to write automated tools on top of. This convention dovetails with [SemVer](http://semver.org), by describing the features, fixes, and breaking changes made in commit messages.

The commit message should be structured as follows:

```
<type>[optional scope]: <description>

[optional body]

[optional footer]
```

---

The commit contains the following structural elements, to communicate intent to the consumers of your library:

1. **fix:** a commit of the _type_ `fix` patches a bug in your codebase (this correlates with `PATCH` in semantic versioning).
2. **feat:** a commit of the _type_ `feat` introduces a new feature to the codebase (this correlates with `MINOR` in semantic versioning).
3. **BREAKING CHANGE:** a commit that has the text `BREAKING CHANGE:` at the beginning of its optional body or footer section introduces a breaking API change (correlating with `MAJOR` in semantic versioning). A breaking change can be part of commits of any _type_. e.g., `fix:`, `feat:`, & `chore:` types would all be valid, in addition to any other _type_.
4. **Others:** commit _types_ other than `fix:` and `feat:` are allowed, for example `@commitlint/config-conventional` (based on the Angular convention) recommends `build:`, `chore:`, `ci:`, `docs:`, `style:`, `refactor:`, `perf:`, `test:`, and others. We also recommend `improvement` for commits that improve a current implementation without adding a new feature or fixing a bug. Notice these types are not mandated by the conventional commits specification, and have no implicit effect in semantic versioning (unless they include a BREAKING CHANGE, which is NOT recommended).

A scope may be provided to a commit's type, to provide additional contextual information and is contained within parenthesis, e.g., `feat(parser): add ability to parse arrays`.

---

## Commit Craft and Atomic Hygiene Invariants

Beyond structural token parsing, every commit and staging decision must satisfy eight engineering hygiene invariants:

1. **Atomic Commits (Single Logical Concern):** Each commit encapsulates one and only one logical change. Isolate bug fixes, feature additions, and formatting refactors into separate commits using selective hunk or path staging (`git add -p` or explicit paths). Atomic boundaries ensure `git revert` and `git bisect` roll back or isolate regressions without discarding unrelated work.
2. **Header Length Budget (`<= 50` Target, `<= 72` Hard Ceiling):** Keep the complete header line (`<type>[optional scope]: <description>`) within 50 characters whenever practical, and never exceed 72 characters so `git log --oneline` and repository web views display subjects without mid-clause truncation.
3. **Imperative Mood in `<description>`:** Write `<description>` in the imperative, present tense (`add`, `patch`, `remove`, `enforce`), never past tense (`added`, `patched`, `fixed`) or gerunds (`adding`, `fixing`). Verify phrasing against the frame: *"If applied, this commit will `<description>`."*
4. **Casing and Punctuation Hygiene:** Begin `<description>` with a lowercase letter immediately after `<type>[scope]: ` unless the leading token is an acronym, proper noun, or case-sensitive identifier (`SQL`, `JWT`, `API`, `README`). Standalone Git subjects without a `<type>:` prefix capitalize the first word, whereas Conventional Commits treats `<type>` as the line opener so `<description>` remains lowercase for `commitlint` compatibility. Never end the header line with a trailing period (`.`).
5. **Specificity Over Vague Noise:** Reject opaque, zero-signal summaries such as `fix stuff`, `tweaked a few things`, `misc updates`, `wip`, `checkpoint`, or `update files`. Name the affected component and concrete behavioral change.
6. **Blank-Line Separation and `72`-Character Body Wrapping:** Separate the header from the body and the body from the footer with one blank line. Wrap prose lines in the body and footer at 72 characters (`git log` indents body text by 4 spaces, keeping rendered lines within 80 columns). Only unbreakable URLs, long file paths, or literal compiler identifiers may exceed 72 columns.
7. **Explain *What* and *Why*, Never Just *How*:** Because `git diff` records exact line mechanics, use the commit body to explain why the change was required (root cause, operational constraint, or user impact), what invariant changed conceptually, and why alternative designs were rejected. Omit the body only when a self-evident single-line change conveys full intent.
8. **Structured Git Trailers and Breaking Changes:** Record issue tracker links (`Fixes #12`, `Closes #142`, `Refs #42`) and API incompatibilities (`BREAKING CHANGE: <migration path>`) in the footer section. While modern parsers also recognize `<type>[scope]!: <description>`, always include `BREAKING CHANGE: <description>` in the body or footer to satisfy strict `v1.0.0-beta.2` compliance and document the caller migration path.

---

## Examples

### Commit message with description and breaking change in body
```
feat: allow config object to extend other configs

BREAKING CHANGE: `extends` key in config file now extends other configs
```

### Commit message with no body
```
docs: correct spelling of CHANGELOG
```

### Commit message with scope
```
feat(lang): add Polish localization support
```

### Commit message explaining root cause and linking an issue
```
fix: prevent slice bounds panic in token parser

Guard trailing delimiter scans when input streams end with consecutive
whitespace characters without a terminating newline.

Fixes #12
```

### Multi-paragraph commit with body bullets and breaking footer
```
feat(auth): add JWT middleware for API routes

Validate bearer tokens and enforce role claims before dispatching
protected route handlers. Password digests remain hashed via bcrypt.

- Add token verification and refresh endpoints
- Reject expired claims with HTTP 401 responses

Closes #142
BREAKING CHANGE: /api/v1/login request payload now requires client_id
```

---

## Introduction

In software development, bugs are most often introduced at the boundaries between applications. Unit testing works great for testing the interactions that an open-source maintainer knows about, but do a poor job of capturing all the interesting, often unexpected, ways that a community puts a library to use.

Anyone who has upgraded to a new patch version of a dependency, only to watch their application start throwing a steady stream of 500 errors, knows how important a readable commit history (and ideally a well maintained CHANGELOG) is to the ensuing forensic process.

The Conventional Commits specification proposes introducing a standardized lightweight convention on top of commit messages. This convention dovetails with SemVer, asking software developers to describe in commit messages, features, fixes, and breaking changes that they make.

By introducing this convention, we create a common language that makes it easier to debug issues across project boundaries.

---

## Specification

The key words “MUST”, “MUST NOT”, “REQUIRED”, “SHALL”, “SHALL NOT”, “SHOULD”, “SHOULD NOT”, “RECOMMENDED”, “MAY”, and “OPTIONAL” in this document are to be interpreted as described in RFC 2119.

1. Commits MUST be prefixed with a type, which consists of a noun, `feat`, `fix`, etc., followed by a colon and a space.
2. The type `feat` MUST be used when a commit adds a new feature to your application or library.
3. The type `fix` MUST be used when a commit represents a bug fix for your application.
4. An optional scope MAY be provided after a type. A scope is a phrase describing a section of the codebase enclosed in parenthesis, e.g., `fix(parser):`
5. A description MUST immediately follow the type/scope prefix. The description is a short description of the code changes, e.g., _fix: array parsing issue when multiple spaces were contained in string._
6. A longer commit body MAY be provided after the short description, providing additional contextual information about the code changes. The body MUST begin one blank line after the description.
7. A footer MAY be provided one blank line after the body (or after the description if body is missing). The footer SHOULD contain additional issue references about the code changes (such as the issues it fixes, e.g., `Fixes #13`).
8. Breaking changes MUST be indicated at the very beginning of the footer or body section of a commit. A breaking change MUST consist of the uppercase text `BREAKING CHANGE`, followed by a colon and a space.
9. A description MUST be provided after the `BREAKING CHANGE: `, describing what has changed about the API, e.g., _BREAKING CHANGE: environment variables now take precedence over config files._
10. The footer MUST only contain `BREAKING CHANGE`, external links, issue references, and other meta-information.
11. Types other than `feat` and `fix` MAY be used in your commit messages.

---

## Why Use Conventional Commits

* Automatically generating CHANGELOGs.
* Automatically determining a semantic version bump (based on the types of commits landed).
* Communicating the nature of changes to teammates, the public, and other stakeholders.
* Triggering build and publish processes.
* Making it easier for people to contribute to your projects, by allowing them to explore a more structured commit history.

---

## FAQ

### How should I deal with commit messages in the initial development phase?
We recommend that you proceed as if you've an already released product. Typically *somebody*, even if its your fellow software developers, is using your software. They'll want to know what's fixed, what breaks etc.

### What do I do if the commit conforms to more than one of the commit types?
Go back and make multiple commits whenever possible. Part of the benefit of Conventional Commits is its ability to drive us to make more organized commits and PRs.

### Doesn’t this discourage rapid development and fast iteration?
It discourages moving fast in a disorganized way. It helps you be able to move fast long term across multiple projects with varied contributors.

### Might Conventional Commits lead developers to limit the type of commits they make because they'll be thinking in the types provided?
Conventional Commits encourages us to make more of certain types of commits such as fixes. Other than that, the flexibility of Conventional Commits allows your team to come up with their own types and change those types over time.

### How does this relate to SemVer?
- Commits of type `fix` should be translated to `PATCH` releases.
- Commits of type `feat` should be translated to `MINOR` releases.
- Commits with `BREAKING CHANGE` in the commits, regardless of type, should be translated to `MAJOR` releases.

### How should I version my extensions to the Conventional Commits Specification, e.g. `@jameswomack/conventional-commit-spec`?
We recommend using SemVer to release your own extensions to this specification (and encourage you to make these extensions!).

### What do I do if I accidentally use the wrong commit type?

#### When you used a type that's of the spec but not the correct type, e.g. `fix` instead of `feat`
Prior to merging or releasing the mistake, we recommend using `git rebase -i` to edit the commit history. After release, the cleanup will be different according to what tools and processes you use.

#### When you used a type *not* of the spec, e.g. `feet` instead of `feat`
In a worst case scenario, it's not the end of the world if a commit lands that does not meet the conventional commit specification. It simply means that commit will be missed by tools that are based on the spec.

### Do all my contributors need to use the conventional commit specification?
No! If you use a squash based workflow on Git lead maintainers can clean up the commit messages as they're merged, adding no workload to casual committers. A common workflow for this is to have your git system automatically squash commits from a pull request and present a form for the lead maintainer to enter the proper git commit message for the merge.
