# bugdocket

[![CI](https://github.com/bugdocket/bugdocket/actions/workflows/ci.yml/badge.svg)](https://github.com/bugdocket/bugdocket/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/bugdocket/bugdocket)](https://github.com/bugdocket/bugdocket/releases)
[![License: MIT](https://img.shields.io/github/license/bugdocket/bugdocket)](LICENSE)

An error tracker you run next to Postgres. Your applications keep the Sentry SDK. You change the DSN, and the exception is an issue you can mute, resolve, or assign. Default grouping normalises incidental values in the message. An SDK `fingerprint` still wins. Owners can add optional organisation rewrite and fingerprint rules under Settings → Grouping; those apply to new events only. After an upgrade that widens normalisation, new events with hashes, IPs, and similar values can open a second issue; issues already stored stay put.

One DSN for the company. A rule sends the error to the team that owns the service. The list opens on production.

Sentry's own install is a different product. bugdocket is not affiliated with Functional Software, Inc. Traces, replays, and logs are dropped. [What bugdocket is](https://www.bugdocket.com/docs/what-it-is/) says the rest.

Stuck, or the first issue showed up? [Ask here, I answer](https://github.com/bugdocket/bugdocket/discussions/49).

## Install

Clone [bugdocket-compose](https://github.com/bugdocket/bugdocket-compose), set a secret, and start it. The image is [`ghcr.io/bugdocket/bugdocket`](https://github.com/bugdocket/bugdocket/pkgs/container/bugdocket). Pin the release tag. The image records `VERSION` (default `dev`), and About and `/api/health` show it.

The [quickstart](https://www.bugdocket.com/docs/quickstart/) goes from that file to the first issue. The [Compose guide](https://www.bugdocket.com/docs/install-compose/) is the same path in detail. A single container, AWS, and Google Cloud are under [Install](https://www.bugdocket.com/docs/install/).

## Work on it

```bash
make dev
```

The UI is [http://localhost:5173](http://localhost:5173). The API is [http://127.0.0.1:8080](http://127.0.0.1:8080). Sign in as `admin@bugdocket`. The password is printed once, in the API log. The first-run wizard then asks for a new password, the organisation, the first team, and the first project, and shows the organisation DSN. Optional panels can be skipped. `make stop` leaves the local Postgres container running.

[Contributing](CONTRIBUTING.md). Every environment variable is on the [configuration page](https://www.bugdocket.com/docs/config-environment/). `TRUSTED_PROXIES` defaults to RFC1918 so a VPC load balancer can pass the client IP. If the API is reachable on those ranges without a proxy that strips `X-Forwarded-For`, set `TRUSTED_PROXIES=none`. Ingest accepts gzip, deflate, Brotli, and zstd, up to 2 MB. `make generate-api` refreshes the UI client after an OpenAPI change. `make erd` refreshes the schema diagram after a migration.

## Licence

[MIT](LICENSE). See [NOTICE](NOTICE) and [TRADEMARK.md](TRADEMARK.md).

Sentry is a trademark of Functional Software, Inc. Slack is a trademark of Slack Technologies, LLC. Linear is a trademark of Linear Orbit, Inc.
