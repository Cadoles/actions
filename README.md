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
| [`ci-go.yml`](.github/workflows/ci-go.yml) | Go | `ci-go.yml@ci-go/v2` | `lint`, `test`, `build`, `vulnerabilities` |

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
    uses: Cadoles/actions/.github/workflows/ci-go.yml@ci-go/v2
```

The checks are then named `ci / lint`, `ci / test` and `ci / build` in
every repository: org-infra requires them on pull requests to `main`
([CI-002](https://cadoles.github.io/standards/rules/ci/#ci-002)).

The `vulnerabilities` job runs `govulncheck`. It is not a required check: its
result changes when a vulnerability is published, without any change of
code. The daily schedule runs it alone on `main`
([SEC-008](https://cadoles.github.io/standards/rules/security/#sec-008)).

### What the workflow checks

The workflow runs the baseline checks itself, with the shared configurations
of [Cadoles/standards](https://github.com/Cadoles/standards), at the version
of the workflow
([CI-006](https://cadoles.github.io/standards/rules/ci/#ci-006)). A project
cannot weaken them: a `Makefile` or a `.golangci.yml` of the project is not
read.

| Job | Runs | Required |
|---|---|---|
| `lint` | `go mod tidy -diff`, `go mod verify`, golangci-lint with `configs/go/.golangci.yml` (formatting, linters, gosec) | yes |
| `test` | `go test -race ./...`, skipped tests listed in the job summary | yes |
| `build` | `go build ./...` | yes |
| `vulnerabilities` | `govulncheck ./...` | no |

Go comes from the `toolchain` directive of `go.mod`, or its `go` directive.
Each job checks that the Go it runs is the one the `toolchain` directive
names, and stops after 15 minutes, 30 for `test`.

The `lint`, `test` and `build` targets of the project's `Makefile` run the
same commands, to reproduce a failure locally; `template-go` provides them.
Checks specific to the project, such as integration tests or an image
build, go in jobs of the project, next to the `ci` job.

### Inputs of `ci-go.yml`

They add context to the checks, never remove one.

| Input | Default | Description |
|---|---|---|
| `working-directory` | `.` | Directory of the Go module. |
| `lint-build-tags` | | Comma-separated build tags also linted, such as `integration`. |
| `goexperiment` | | Value of `GOEXPERIMENT` for every job, such as `simd`. |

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
