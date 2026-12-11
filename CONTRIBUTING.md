# Contributing

Thanks for helping with the YellowCard Go SDK. This guide covers setup, the
checks to run, sandbox tests, the commit rules and pull requests.

## Setup

You need Go 1.26 or newer (the `go` line in `go.mod`). Clone the repository,
then download the modules from its root:

```bash
go mod download
```

No other setup is needed.

## Checks before a pull request

Run these from the repository root:

```bash
go build ./...
go vet ./...
go test ./...
go test -race ./...
go mod tidy -diff
go build ./examples/...
gofmt -l .
golangci-lint run             # v2.15
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
```

`go test ./...` is offline: it needs no credentials and no network.
`.github/workflows/ci.yml` runs these checks on every pull request, on Go 1.26
and 1.27.

## Sandbox tests

Sandbox tests are opt-in and call `https://sandbox.api.yellowcard.io`. Copy the
credentials template and fill in `YC_API_KEY` and `YC_SECRET_KEY` with your
sandbox credentials. Never commit `.env.test`.

```bash
cp .env.test.example .env.test
YC_SANDBOX=1 go test -count=1 -run Sandbox ./...                      # read-only tests
YC_SANDBOX=1 YC_SANDBOX_WRITE=1 go test -count=1 -run Sandbox ./...   # also state-changing tests
```

- The template is [.env.test.example](.env.test.example). Variables already set
  in the environment win over `.env.test`.
- `YC_SANDBOX_WRITE=1` runs the state-changing tests, which create real sandbox
  resources.
- Always pass `-count=1`, so the test cache does not replay stale passes.
- Every new endpoint needs an opt-in sandbox test.
- The sandbox workflow never runs on pull requests.

See [Sandbox testing](README.md#sandbox-testing) in the README for the details
and the known sandbox behaviour.

## Commit rules

- Write subject lines in the imperative and in sentence case, with no type
  prefix and no trailing period: `Add Dependabot config for gomod and
  github-actions`.
- Make one logical change per commit.
- **Never add a `Co-Authored-By` or any AI-attribution trailer.**
- Never commit `.env.test` or any secret.
- Every user-visible change adds a line under `## [Unreleased]` in
  [CHANGELOG.md](CHANGELOG.md), in the matching Keep a Changelog section
  (Added, Changed, Deprecated, Removed, Fixed, Security). A breaking change
  ends with "(breaking)".

## Pull requests

`main` and `development` are protected: direct pushes and force pushes are
rejected, and a pull request can only be merged once both CI checks,
`test (1.26.x)` and `test (1.27.x)`, pass. No review approval is required.

Changes flow in one direction: feature branch → `development` → `main`.

| Pull request | Merge method | Why |
|---|---|---|
| feature branch → `development` | **squash** | One commit per pull request, titled after it; work-in-progress commits are dropped and a feature reverts in one step |
| `development` → `main` (release) | **merge commit**, never squash | `main` gets the same commits as `development`, so the branches never drift and every release tag sits on history `development` shares |

GitHub enforces the methods with repository rulesets: `main` accepts only
merge commits, and `development` accepts squash merges and merge commits
(merge commits only for the sync from `main` below). Rebase merges are
switched off. `development` is the default branch, so Dependabot and
`gh pr create` without `--base` target it.

Open feature pull requests against `development`:

```bash
git switch development
git pull --ff-only
git switch -c <branch>
# commit your change
git push -u origin <branch>
gh pr create --base development --fill
gh pr checks --watch
gh pr merge --squash --delete-branch
git switch development
git pull --ff-only
```

The squash commit's subject is the pull request title, so write the title
like a commit subject (see [Commit rules](#commit-rules)).

A release merges `development` into `main` with a merge commit. Never pass
`--delete-branch` here: it would delete `development`.

```bash
gh pr create --base main --head development --title "Release vX.Y.Z" --body "Release vX.Y.Z."
gh pr checks development --watch
gh pr merge development --merge
```

The maintainer then tags the merge commit on `main`, following
[docs/RELEASING.md](docs/RELEASING.md).

An urgent fix to a release is the only change that goes straight to `main`:
branch from `main`, open the pull request against `main`, merge it with a
merge commit, and tag it. Then bring `development` up to date with a pull
request from `main` into `development`, also merged with a merge commit:

```bash
gh pr create --base development --head main --title "Sync development with main" --body "Bring development up to date with main."
gh pr checks main --watch
gh pr merge main --merge
```

## Project rules

[AGENTS.md](AGENTS.md) is the source of truth for the architecture, naming,
code style and testing rules. Read it before changing code.
