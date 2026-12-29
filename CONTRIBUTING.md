# Contributing to A11y Sift

## Before committing

Run these checks from the repository root. Format changed Go files first.

```sh
go -C .agents/skills/a11y-sift fmt ./...
go -C .agents/skills/a11y-sift vet ./...
go -C .agents/skills/a11y-sift test ./...
git diff --cached --check
```

## Commit messages

Use [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/).
Write a short imperative summary in English. Keep each commit focused on
one change. Add a body when the reason or trade-off is worth preserving.

```text
<type>[optional scope][!]: <summary>

[optional body]

[optional footer]
```

The following examples illustrate the convention. Use a message only when
the corresponding change is ready.

| Type | Example |
| --- | --- |
| Project setup | `chore(repo): initialize the A11y Sift Go skill` |
| Feature | `feat(audit): detect missing page titles` |
| Bug fix | `fix(audit): allow empty alt text on decorative images` |
| Test | `test(audit): cover whitespace-only titles` |
| Documentation | `docs(skill): explain the limits of static HTML checks` |
| Refactoring | `refactor(cli): separate argument parsing from output formatting` |
| Dependencies | `build(deps): add the Go HTML parser` |
| Continuous integration | `ci: run Go tests on pull requests` |

Use `!` or a `BREAKING CHANGE:` footer for an incompatible change. Explain
how callers should migrate, for example

```text
feat(cli)!: rename the report output flag

BREAKING CHANGE: Replace --out with --output in CLI invocations.
```
