<div align="center">

# Auth Service

Identity, tokens and sessions management.

[![CI](https://github.com/dz-market/svc-auth/actions/workflows/ci.yml/badge.svg)](https://github.com/dz-market/svc-auth/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/codecov/c/github/dz-market/svc-auth/main)](https://app.codecov.io/gh/dz-market/svc-auth)
[![Go version](https://img.shields.io/github/go-mod/go-version/dz-market/svc-auth)](go.mod)
[![Release](https://img.shields.io/github/v/release/dz-market/svc-auth)](https://github.com/dz-market/svc-auth/releases)
[![License](https://img.shields.io/github/license/dz-market/svc-auth)](LICENSE)

</div>

## Run

Requires Docker Compose and Task. Clone `infra` alongside this repository and follow its [setup instructions](https://github.com/dz-market/infra#getting-started).

```bash
task --dir ../infra up -- auth
```

## Development

Requires Go. Follow the [infra local development instructions](https://github.com/dz-market/infra#local-development) to configure the environment.

```bash
task --dir ../infra up -- --deps auth
cp .env.example .env # adjust connection settings
go run ./cmd/service
```

Infra applies migrations from the image. If your checkout contains newer migrations, run `task migrate:up` before starting the service.
This command requires Goose.

## Verification

Run `task verify` to lint the code and run tests. Requires `golangci-lint` and Docker.