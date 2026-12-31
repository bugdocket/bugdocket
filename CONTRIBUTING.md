# Contributing

By opening a pull request or otherwise submitting a patch, you license your
contribution under the MIT License that covers this repository (see
[LICENSE](LICENSE)). Do not submit code you cannot offer on those terms.

Do not describe a fork as “bugdocket” ([TRADEMARK.md](TRADEMARK.md)).

## Commits

Conventional Commits, imperative, subject ≤72 characters: `type(scope): summary`

Types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`, `ci`. Scope is
optional (`api`, `ui`, `db`).

## Local work

```bash
make dev
```

After OpenAPI changes: `make generate-api`. After schema migrations: `make erd`.

Do not edit a migration file that a release has already applied. Add the next
`NNN_description.sql` instead. CI fails if a `.sql` file from the latest
release tag changed or was removed.

PRs and merges to `main` run lint, test, and build. A GitHub Release and
`ghcr.io/bugdocket/bugdocket` image (`linux/amd64` and `linux/arm64`) are
published only from the manual Release workflow.

Do not commit `.env`, `.local/`, secrets, or gitignored files.
