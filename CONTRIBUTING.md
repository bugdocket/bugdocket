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

CI also restores the latest release database dump and migrates it to the
current schema. The Release workflow writes that dump (`upgrade.sql`) from the
image being published. Until a release includes the asset, CI uses
`backend/internal/store/testdata/upgrade-v0.0.5.sql`.

PRs and merges to `main` run lint, test, and build. The manual Release workflow
boots the `linux/amd64` image, checks `/api/health`, and writes `upgrade.sql`
before it publishes the GitHub Release and the `ghcr.io/bugdocket/bugdocket`
image (`linux/amd64` and `linux/arm64`).

Do not commit `.env`, `.local/`, secrets, or gitignored files.
