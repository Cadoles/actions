# AGENTS.md

## Project

Shared GitHub Actions workflows of the Cadoles organization. Every project
of the organization calls them: a change here changes the CI of all of
them. The rules behind them are the Cadoles engineering standards
(<https://cadoles.github.io/standards/>).

## Layout

- `.github/workflows/ci-<language>.yml`: baseline CI of a language profile
  (CI-002), called with `workflow_call`.
- `.github/workflows/ci.yml`: CI of this repository; runs each shared
  workflow against `testdata/`.
- `testdata/<language>/`: minimal project of each language, with the
  standard Makefile targets.
- `.yamllint.yaml`, `.markdownlint.yaml`: copies of the shared
  configurations of `Cadoles/standards` (`configs/`).

## Commands

Dependencies: `pip install -r requirements.txt`, Go, and Node.js for `npx`.

- `make lint`: run actionlint and zizmor on the workflows, lint YAML and
  Markdown.

## Conventions

- Job names of the baseline CI are `lint`, `test` and `build`: required
  checks depend on them (CI-002). Never rename them.
- Jobs call the standard targets of the project (`make lint`, `make test`,
  `make build`) rather than inlining build logic (CI-006).
- Checks whose result changes without a change of code, such as
  vulnerability scans, are separate jobs and never required (SEC-008).
- Third-party actions are pinned to a full commit SHA with the version in
  a comment; `persist-credentials: false` on every checkout; `permissions:`
  default to `contents: read` (SEC-009).
- Values from `inputs` reach `run:` scripts through `env:`, never
  interpolated.

## Do not

- Break the inputs or job names of a released major version: callers
  reference each workflow by its own major tag, such as `ci-go/v1`
  (CI-003).
- Edit `.yamllint.yaml`, `.markdownlint.yaml` or
  `testdata/go/.golangci.yml` here: change them in `Cadoles/standards`.
