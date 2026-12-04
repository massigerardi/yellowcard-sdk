# Releasing

This guide cuts the annotated `v0.1.0` tag on `main` and warms the Go module
proxy. Follow it top to bottom. Each step gives the exact commands and what a
good result looks like. Every push is a **human step**: the maintainer runs it.
Agents and factory jobs never create, push or delete tags.

## 1. Prerequisites

- The Go module proxy fetches the module from
  `https://github.com/ambulando/yellowcard-sdk`, the repository the module path
  names. That repository must exist, be public and receive the push, or the
  proxy cannot fetch the tag.
- You need a git remote that points to it. Check with `git remote -v`. In this
  checkout `origin` is a different repository (`massigerardi/yellowcard-sdk`),
  so add one:

  ```bash
  git remote add ambulando git@github.com:ambulando/yellowcard-sdk.git
  git remote -v
  ```

  `git remote -v` then lists `ambulando` with
  `git@github.com:ambulando/yellowcard-sdk.git`. Every push and `ls-remote`
  command below uses the remote name `ambulando`.
- CI and Dependabot only run in the GitHub repository that hosts them, and
  Dependabot only on that repository's default branch.
- `GOPRIVATE` and `GONOPROXY` must not match the module path, or the warm-up
  skips the proxy. Check:

  ```bash
  go env GOPRIVATE GONOPROXY
  ```

  Neither line may match `github.com/ambulando/yellowcard-sdk` (for example
  `github.com/ambulando/*`). Empty lines are good.

## 2. The published `v1.0.0`

`v1.0.0` (commit `f01d28a`) is already in `proxy.golang.org` and
`sum.golang.org`, and neither can remove it. Check:

```bash
GOPROXY=https://proxy.golang.org go list -m -versions github.com/ambulando/yellowcard-sdk
```

Today this prints `github.com/ambulando/yellowcard-sdk v1.0.0`. Because
`v1.0.0` is the highest version, `@latest` resolves to it. After `v0.1.0` is
published, callers must ask for `@v0.1.0` explicitly until `v1.0.0` is
retracted.

Retracting `v1.0.0` is a separate decision the maintainer makes, after
`v0.1.0` is published. The procedure is in
[Retract `v1.0.0`](#retract-v100-maintainers-decision) below.

## 3. Where to tag

Run the release from the main checkout on `main`, never from a factory
worktree. Tags are shared by every worktree, so a tag made on a job branch
points at an unmerged commit.

```bash
git switch main
git status
```

`git status` prints `On branch main` and `nothing to commit, working tree
clean`.

## 4. Pre-release checks

Run the validation commands from `AGENTS.md` ("Validation commands") from the
repository root:

```bash
go build ./...
go vet ./...
go test ./...
go test -race ./...
go mod tidy -diff
go build ./examples/...
gofmt -l .
golangci-lint run
go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...
```

Every command exits 0. `gofmt -l .` and `go mod tidy -diff` print nothing,
and govulncheck reports `No vulnerabilities found.`

Then run the read-only sandbox tests. They need a filled-in `.env.test` (see
`CONTRIBUTING.md`):

```bash
YC_SANDBOX=1 go test -count=1 -run Sandbox ./...
```

Every package prints `ok` or `no test files`, and none prints `FAIL`.

## 5. Stray-tag check

```bash
git tag -l 'v*'
git ls-remote --tags ambulando
GOPROXY=https://proxy.golang.org go list -m -versions github.com/ambulando/yellowcard-sdk
```

`v0.1.0` must not exist anywhere yet. Locally, `git tag -l 'v*'` prints only
`v1.0.0`, the known stray lightweight tag on old commit `f01d28a`. The proxy
lists only `v1.0.0`. Step 8 pushes only the release tag by name, which keeps
the local `v1.0.0` off the remote. Deleting it locally (`git tag -d v1.0.0`) is
optional and changes nothing on the proxy.

## 6. Release commit

1. In `CHANGELOG.md`, move every entry under `## [Unreleased]` to a new
   `## [0.1.0] - YYYY-MM-DD` heading dated the day you tag, and leave an empty
   `## [Unreleased]` heading above it:

   ```markdown
   ## [Unreleased]

   ## [0.1.0] - YYYY-MM-DD

   ### Added
   ...
   ```

2. Add the Keep a Changelog link definitions at the bottom of `CHANGELOG.md`:

   ```markdown
   [Unreleased]: https://github.com/ambulando/yellowcard-sdk/compare/v0.1.0...HEAD
   [0.1.0]: https://github.com/ambulando/yellowcard-sdk/releases/tag/v0.1.0
   ```

3. Check that `sdkVersion` equals the release version without the `v`:

   ```bash
   grep -n 'const sdkVersion' internal/transport/client.go
   ```

   It prints `const sdkVersion = "0.1.0"`.

4. Commit, following the commit rules in `CONTRIBUTING.md`:

   ```bash
   git add CHANGELOG.md
   git commit -m "Release v0.1.0"
   git status
   ```

   `git status` shows a clean tree on `main`.

## 7. Create the tag

```bash
git tag -a v0.1.0 -m "v0.1.0"
git cat-file -t v0.1.0
git rev-parse 'v0.1.0^{commit}'
git rev-parse main
```

`git cat-file -t v0.1.0` prints `tag` (an annotated tag, not a lightweight
one), and the last two commands print the same commit hash.

## 8. Push (human step)

The maintainer runs these. Push `main`, then the tag by name:

```bash
git push ambulando main
git push ambulando v0.1.0
git ls-remote ambulando refs/tags/v0.1.0
```

`git ls-remote` prints one line ending in `refs/tags/v0.1.0`. Never use
`git push --tags`: it would also push the stray `v1.0.0`.

## 9. Warm the proxy

```bash
GOPROXY=https://proxy.golang.org go list -m github.com/ambulando/yellowcard-sdk@v0.1.0
GOPROXY=https://proxy.golang.org go list -m -versions github.com/ambulando/yellowcard-sdk
```

The first command prints `github.com/ambulando/yellowcard-sdk v0.1.0`. Before
the tag is pushed it fails with `404 Not Found`. The second command then lists
`v0.1.0`.

## Retract `v1.0.0` (maintainer's decision)

Do this only after step 9, and only if the maintainer decides to. A retraction
must be published in a version higher than `v1.0.0`, so `v1.0.1` retracts
`v1.0.0` and itself, and `@latest` falls back to the highest version that is
not retracted (https://go.dev/ref/mod#go-mod-file-retract).

1. On `main`, add this line to `go.mod` and check that `go mod tidy -diff`
   still prints nothing:

   ```
   retract [v1.0.0, v1.0.1] // published by mistake; use v0.x
   ```

   ```bash
   go mod tidy -diff
   git add go.mod
   git commit -m "Retract v1.0.0"
   ```

2. Tag the commit with an annotated tag and check it as in step 7:

   ```bash
   git tag -a v1.0.1 -m "v1.0.1"
   git cat-file -t v1.0.1
   git rev-parse 'v1.0.1^{commit}'
   git rev-parse main
   ```

   `git cat-file -t v1.0.1` prints `tag`, and the last two commands print the
   same commit hash.

3. Push `main`, then the tag by name (human step):

   ```bash
   git push ambulando main
   git push ambulando v1.0.1
   git ls-remote ambulando refs/tags/v1.0.1
   ```

   `git ls-remote` prints one line ending in `refs/tags/v1.0.1`.

4. Warm the proxy, then verify `@latest`:

   ```bash
   GOPROXY=https://proxy.golang.org go list -m github.com/ambulando/yellowcard-sdk@v1.0.1
   GOPROXY=https://proxy.golang.org go list -m github.com/ambulando/yellowcard-sdk@latest
   ```

   The second command prints `github.com/ambulando/yellowcard-sdk v0.1.0`.
   Keep the `retract` line in `go.mod` in later releases.

## 10. If a release is bad

Never move, delete or force-push a tag after it has been pushed: the proxy and
the checksum database keep the first content they saw. Publish a fixed version
and retract the bad one instead.

The go command reads `retract` directives only from the `go.mod` of the
highest published version, even when that version retracts itself
(https://go.dev/ref/mod#go-mod-file-retract). So once `v1.0.1` exists, a
`retract` line in a later `v0.x` has no effect. Retracting a bad `v0.x` takes a
new self-retracting `v1.0.x` tag, higher than every published version.

The steps use bad `v0.1.0`, fixed `v0.1.1` and retraction tag `v1.0.2` as an
example. Substitute your own versions.

1. Find the highest published version:

   ```bash
   GOPROXY=https://proxy.golang.org go list -m -retracted -versions github.com/ambulando/yellowcard-sdk
   ```

   In the example this prints
   `github.com/ambulando/yellowcard-sdk v0.1.0 v1.0.0 v1.0.1`. `-retracted` is
   needed because plain `-versions` hides retracted versions such as `v1.0.1`,
   and the new tag must be higher than those too. The retraction tag is the
   next `v1.0.x` above the highest version: `v1.0.2`.

2. Publish the fixed `v0.1.1` first, by following sections 3 to 9 of this
   guide (Where to tag, Pre-release checks, Stray-tag check, Release commit,
   Create the tag, Push, Warm the proxy) with `v0.1.1` in place of `v0.1.0`.
   If the retraction tag goes out first, every published version is retracted
   and `@latest` fails with `no matching versions for query "latest"`.

3. On `main`, edit `go.mod`. Widen the self-retraction to cover the new tag and
   add a line for the bad version:

   ```
   retract [v1.0.0, v1.0.2] // published by mistake; use v0.x

   retract v0.1.0 // bad release; use v0.1.1
   ```

   The first line replaces `retract [v1.0.0, v1.0.1]`. Keep every other earlier
   `retract` line: the new tag's `go.mod` replaces the old one as the only place
   retractions are read. Then check and commit:

   ```bash
   go mod tidy -diff
   git add go.mod
   git commit -m "Retract v0.1.0"
   ```

   `go mod tidy -diff` prints nothing.

4. Tag the commit with an annotated tag:

   ```bash
   git tag -a v1.0.2 -m "v1.0.2"
   git cat-file -t v1.0.2
   git rev-parse 'v1.0.2^{commit}'
   git rev-parse main
   ```

   `git cat-file -t v1.0.2` prints `tag`, and the last two commands print the
   same commit hash.

5. Push `main`, then the tag by name (human step):

   ```bash
   git push ambulando main
   git push ambulando v1.0.2
   git ls-remote ambulando refs/tags/v1.0.2
   ```

   `git ls-remote` prints one line ending in `refs/tags/v1.0.2`.

6. Warm the proxy, then verify `@latest` and the retraction:

   ```bash
   GOPROXY=https://proxy.golang.org go list -m github.com/ambulando/yellowcard-sdk@v1.0.2
   GOPROXY=https://proxy.golang.org go list -m github.com/ambulando/yellowcard-sdk@latest
   GOPROXY=https://proxy.golang.org go list -m -retracted -f '{{.Version}} {{.Retracted}}' github.com/ambulando/yellowcard-sdk@v0.1.0
   ```

   The first command prints `github.com/ambulando/yellowcard-sdk v1.0.2`, the
   second `github.com/ambulando/yellowcard-sdk v0.1.1`, and the third
   `v0.1.0 [bad release; use v0.1.1]`, the comment on the `retract` line.

If `v1.0.1` has not been published yet, `v1.0.0` is still the highest version,
so publish the fixed `v0.x` first and then add the bad version's `retract` line
to the `go.mod` change in
[Retract `v1.0.0`](#retract-v100-maintainers-decision).

## Later releases

Later releases repeat these steps with their own version, and the release
commit sets `sdkVersion` in `internal/transport/client.go` to that version.
