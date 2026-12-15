# actions

Shared GitHub Actions workflows of the Cadoles organization
([CI-001](https://cadoles.github.io/standards/rules/ci/#ci-001)). Projects
call them instead of maintaining their own copy, so fixes and hardening land
once for every project.

![License: GPL-3.0-or-later](https://img.shields.io/badge/license-GPL--3.0--or--later-blue)

Each workflow has its own versions, tagged after it: `ci-go/v1.2.0`. Its
major tag, `ci-go/v1`, follows the latest release without breaking changes
([CI-003](https://cadoles.github.io/standards/rules/ci/#ci-003)).

## Workflows

| Workflow | Profile | Reference | Jobs |
|---|---|---|---|
| [`ci-go.yml`](.github/workflows/ci-go.yml) | Go | `ci-go.yml@ci-go/v1` | `lint`, `test`, `build`, `vulnerabilities` |

## Getting started

Call the workflow of the language profile from a job named `ci`, in
`.github/workflows/ci.yml`:

```yaml
name: ci

on:
  pull_request:
  push:
    branches: [main]
  schedule:
    - cron: "0 6 * * *"

permissions:
  contents: read

jobs:
  ci:
    uses: Cadoles/actions/.github/workflows/ci-go.yml@ci-go/v1
```

The checks are then named `ci / lint`, `ci / test` and `ci / build` in
every repository: org-infra requires them on pull requests to `main`
([CI-002](https://cadoles.github.io/standards/rules/ci/#ci-002)).

The `vulnerabilities` job runs `govulncheck`. It is not a required check: its
result changes when a vulnerability is published, without any change of
code. The daily schedule runs it alone on `main`
([SEC-008](https://cadoles.github.io/standards/rules/security/#sec-008)).

### What the project provides

The jobs call the standard targets of the project
([DEV-002](https://cadoles.github.io/standards/rules/development/#dev-002)),
so CI gives the same result as a local run
([CI-006](https://cadoles.github.io/standards/rules/ci/#ci-006)):

| Job | Runs | Installed by the workflow |
|---|---|---|
| `lint` | `make lint` | Go from `go.mod`, golangci-lint |
| `test` | `make test` | Go from `go.mod` |
| `build` | `make build` | Go from `go.mod` |
| `vulnerabilities` | `govulncheck ./...` | Go from `go.mod`, govulncheck |

### Inputs of `ci-go.yml`

| Input | Default | Description |
|---|---|---|
| `working-directory` | `.` | Directory of the Go module. |
| `golangci-lint-version` | `v2.16.0` | Version of golangci-lint. |
| `govulncheck-version` | `v1.11.0` | Version of `golang.org/x/vuln`. |

## Contributing

The `ci` workflow of this repository lints the workflows and runs each
shared workflow against a module of [`testdata/`](testdata/), the way a
project calls it. To lint locally, install Python, Go and Node.js, then run:

```sh
pip install -r requirements.txt
make lint
```

A change to the inputs or job names of a workflow is a breaking change: it
needs a new major version of that workflow.

Third-party actions are pinned to a full commit SHA, with the version in a
comment
([SEC-009](https://cadoles.github.io/standards/rules/security/#sec-009)).
Read [CONTRIBUTING](https://github.com/Cadoles/.github/blob/main/CONTRIBUTING.md)
before opening a pull request.

## License

[GPL-3.0-or-later](LICENSE).
