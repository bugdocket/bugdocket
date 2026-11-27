# Contributing

By opening a pull request or otherwise submitting a patch, you license your
contribution under the same PolyForm Shield License 1.0.0 that covers this
repository (see [LICENSE](LICENSE)). Do not submit code you cannot offer on
those terms.

This is source-available software, not OSI open source. Do not describe a
fork as “bugdocket” ([TRADEMARK.md](TRADEMARK.md)).

## Commits

Conventional Commits, imperative, subject ≤72 characters: `type(scope): summary`

Types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `ci`. Scope is
optional (`api`, `ui`, `db`).

## Local work

```bash
make dev
```

After OpenAPI changes: `make generate-api`. After schema migrations: `make erd`.

PRs and merges to `main` run lint, test, and build. A GitHub Release and
`ghcr.io/bugdocket/bugdocket` image are published only from the manual Release
workflow (private while this repository is private).

Do not commit `.env`, `.local/`, secrets, or gitignored files.
