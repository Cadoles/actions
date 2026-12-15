# AGENTS.md

## Project

Shared GitHub Actions workflows of the Cadoles organization. Every project
of the organization calls them: a change here changes the CI of all of
them. The rules behind them are the Cadoles engineering standards
(<https://cadoles.github.io/standards/>).

## Layout

- `.github/workflows/<subject>.yml`: one shared workflow per subject,
  called with `workflow_call`: `go.yml` is the baseline CI of the Go
  profile (CI-002); a language profile gets `<language>.yml`, container
  images `docker.yml`.
- `.github/workflows/ci.yml`: CI of this repository; runs each shared
  workflow against `testdata/`.
- `testdata/<language>/`: minimal project of each language.
- `.yamllint.yaml`, `.markdownlint.yaml`: copies of the shared
  configurations of `Cadoles/standards` (`configs/`).

## Commands

Dependencies: `pip install -r requirements.txt`, Go, and Node.js for `npx`.

- `make lint`: run actionlint and zizmor on the workflows, lint YAML and
  Markdown.

## Conventions

- Job names of the baseline CI are `lint`, `test` and `build`: required
  checks depend on them (CI-002). Never rename them.
- Jobs run the baseline checks themselves, with the shared configurations
  of `Cadoles/standards` at the commit named by `STANDARDS_REF`; they never
  read a Makefile or a linter configuration of the project (CI-006).
- Inputs add context to the checks (build tags, `GOEXPERIMENT`), never
  remove one. Tool versions are not inputs.
- Checks whose result changes without a change of code, such as
  vulnerability scans, are separate jobs and never required (SEC-008).
- Third-party actions are pinned to a full commit SHA with the version in
  a comment; `persist-credentials: false` on every checkout; `permissions:`
  default to `contents: read` (SEC-009).
- Values from `inputs` reach `run:` scripts through `env:`, never
  interpolated.

## Do not

- Break the inputs or job names of a released major version: callers
  reference each workflow by its own major tag, such as `go/v1`
  (CI-003).
- Edit `.yamllint.yaml` or `.markdownlint.yaml` here: change them in
  `Cadoles/standards`.
