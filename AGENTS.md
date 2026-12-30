# AGENTS.md

Guidance for coding agents working in this repository.

## What this repo is

Everyday terminal tools (`tools pomodoro`, …) in Go, shipped as one static binary
(`tools`) for macOS and Linux, amd64 and arm64, no CGO. `install.sh` downloads the
release and installs it at `~/.local/bin/tools`. The terminal layer is
`tcell/v3`; config is YAML (`go.yaml.in/yaml/v3`). The CLI uses only the standard
library, no cobra.

Commit messages (Conventional Commits), code comments, README and user-facing
texts are in Portuguese (Brazilian). Commit only when the user asks.

## Hard rules

- **One screen loop goroutine.** A `panic` in another goroutine would not restore
  the terminal. A tool opens the screen only through `Env.OnScreen`, which keeps
  `Fini()` and the signal handling.
- **Signals are captured only once a screen opens.** Before that the default
  action applies, so a pipe tool blocked on stdin still dies on `Ctrl+C`.
- **Warnings go through `Env.Warn`**, printed to stderr after the screen closes:
  with the screen open the text would be lost.
- **A tool writes only its own files.** `<tool>.yaml` through `Env.SaveConfig`,
  with only the keys the person changed; data such as the pomodoro history goes
  under `Env.DataDir` (empty: write nothing). The `.example` files are never read
  at runtime.
- **No `init()` registration.** Tools are listed explicitly in
  `cmd/tools/registry.go`.
- **A tool never imports another tool**, only the common packages.
- **Code is born inside the tool** and moves to `internal/` only when a second
  tool needs it.
- External programs (notification, audio) get separate arguments, never a shell
  string, and their absence never stops the tool.

`sound` (system player), `config` (YAML load and save, plus `config/xdg`, the
user directories) and `tui` (`canvas`, `runloop`, `screentest`, the base of
`input`, dialog, menu, settings and footer hints) are modules of
`github.com/hatus/go-libs`; a fix in them is made there. `go.mod` pins the
versions: update one with `go get github.com/hatus/go-libs/<module>@vX.Y.Z &&
go mod tidy` and validate with `GOWORK=off`. A `go.work` outside the repository
is optional, for local library changes; never add a `replace` to `go.mod`.
`scripts/test-install.sh` builds with `GOWORK=off`; to try it against a local
`go-libs`, set `GOWORK` to the absolute path of your `go.work` file.

XDG variables count only when absolute, in the program and in `install.sh`
alike. Without an absolute base the directory is empty: check it before any
`filepath.Join`, which would turn it into a path in the current directory.

A `go-libs` bump is `chore(deps)`, which cuts no release; if it fixes something
users see, title the squash commit `fix(deps)`.

## Code conventions

The goal is code a newcomer reads once. `golangci-lint run` (`.golangci.yml`)
enforces part of this and must pass; never silence a linter without
`//nolint:<linter> // <reason>`.

**Language.** Identifiers in English; comments, commits and user-facing text in
pt-BR.

**Names.** Length follows scope. One or two letters only for receivers, short
loop indices, coordinates and the idioms `ok`, `err`, `ctx`, `t *testing.T`,
`w io.Writer`, `r io.Reader`. Unexported bool struct fields read as a question
(`isRunning`). No stuttering.

**Functions.** One job each, about 40 lines, at most 4 parameters (`ctx` not
counted; beyond that pass a struct; drawing helpers are exempt). Return early.

**Files.** One responsibility per file; split a file that passes ~400 lines.
`_test.go` files are exempt from the length limits.

**Layers.** `rules.go` is pure (no tty, clock or I/O). `session.go` is the state
machine, testable without a terminal, with the clock injected. `draw.go` only
draws. Dependencies come in as values; add an interface, on the consumer side,
only when there are two implementations or a test needs one.

**Config keys.** Each tool declares constants for its schema keys; no key literal
outside the schema and those constants. A domain number gets a named constant.

## Commands

```bash
go mod tidy -diff
go build ./...
go vet ./...
golangci-lint run                        # also checks gofmt
go test -race ./...
bash scripts/test-install.sh             # install.sh against a local release
shellcheck install.sh scripts/*.sh
goreleaser release --snapshot --clean    # 4 binaries in dist/
bash scripts/check-packages.sh               # contents of the 4 packages in dist/
bash scripts/third-party-licenses.sh         # writes THIRD_PARTY_LICENSES
bash scripts/test-third-party-licenses.sh    # that script, including a missing license
bash scripts/test-temp-guard.sh              # the tests stop if mktemp -d fails (run by test-install.sh)
make gif                                 # re-record the README GIF and stills in docs/assets/ (vhs, python3)
```

Environment overrides: `TOOLS_CLI_CONF` (config dir), `TOOLS_CLI_SOUNDS` (sounds
dir), `XDG_DATA_HOME` (data, where the pomodoro history lives), `HOME` (install
target). Point the first three at temporary paths when running by hand; `make dev`
already does.

Screen captures (text and style) are stored in `testdata/*.golden` and compared
by `screentest.Assert`; `UPDATE_SNAPSHOTS=1 go test ./...` rewrites them, only
when the change on screen is intended.

## Layout

| Path | Role |
|---|---|
| `cmd/tools/` | dispatcher (`main.go`), screen, menu and `Env` (`run.go`), `registry.go` |
| `internal/tool/` | `Tool` and `Env`, the contract; the event loop is `go-libs/tui/runloop` |
| `internal/tool/pomodoro/` | `rules.go`, `session.go`, `events.go`, `modal.go`, `confirm.go`, `settings.go`, `schema.go`, `args.go`, `draw.go`, `theme.go`, `digits.go`, `ambient.go`, `launch.go`, `notify.go`, `history.go`, `report.go`, `report_command.go`, `report_view.go` |
| `internal/input/` | tcell events → typed events: aliases of `go-libs/tui/input` with its default keys |
| `internal/config/` | on top of `go-libs/config`: config dir, defaults → `<tool>.yaml` |
| `internal/sound/` | alarm and focus sound names and sounds dir, on top of `go-libs/sound` |
| `sounds/` | `.wav` files generated by `scripts/sounds` (`make sounds`), never edited by hand |
| `scripts/sounds/` | dev-only synthesizer for `sounds/`; integer math, so the output is byte-identical everywhere |
| `scripts/demo/` | README GIF and stills: `pomodoro.tape` (vhs) and `history.py` (sample history, dated from today, for the report). Dev-only, never shipped |
| `docs/assets/` | the README GIF and PNGs, recorded by `make gif`, never edited by hand |
| `install.sh` | release download + sha256 + install (bash 3.2, body inside `main`) |
| `scripts/third-party-licenses.sh` | license texts of Go and of every third-party module linked on the 4 targets → `THIRD_PARTY_LICENSES` (generated, ignored by Git) |
| `scripts/check-packages.sh` | asserts the exact file list of the 4 packages in `dist/` |
| `docs/plans/` | design decisions |

## Adding a tool

Create a package under `internal/tool/` with `Definition() tool.Tool`, add it to
`builtinTools()` in `cmd/tools/registry.go` and add `conf/<name>.yaml.example`
with every schema key at its default (`TestExampleConfigsMatchSchemas`). A tool
that only uses stdin and stdout never calls `Env.OnScreen`.

## Release

`.github/workflows/release.yml` runs release-please on every push to `main`;
merging its release PR tags and creates a draft release, and goreleaser attaches
the binaries and publishes it. Never tag by hand nor edit `CHANGELOG.md` or
`.release-please-manifest.json`. The bot opens that PR with `GITHUB_TOKEN`, so
its CI run waits for someone with write access to approve it; the required
checks must pass before the merge.

Archives are named `tools_<os>_<arch>.tar.gz` with no version, so `install.sh`
can fetch `releases/latest/download/…`.

**Build.** The release checks out the tag (`tag_name` from release-please, or the
`workflow_dispatch` input) and compiles the committed `go.mod` and `go.sum`:
no release step runs `go mod tidy` or edits them. The only GoReleaser hook
writes `THIRD_PARTY_LICENSES`; it fails the release when a linked module has no
license file.

**Third-party licenses.** Every package carries `THIRD_PARTY_LICENSES`.
`install.sh` copies it to the data dir only when the package has it, because
the script on `main` also installs older releases. Modules under
`github.com/hatus/` are first-party and left out. A new dependency with a
copyleft license needs the maintainer's decision: the script collects texts, it
does not judge them.

**Pinned versions.** GoReleaser `v2.20.7` (in `ci.yml` and `release.yml`, change
both), golangci-lint `v2.15.0`, and every Action by commit SHA with its version
in a comment (Dependabot updates both; the GoReleaser and golangci-lint
versions are bumped by hand). `govulncheck-action` still installs the latest
`govulncheck`.

**CI.** `ci.yml` runs on pull requests (release PRs included), pushes to `main`
and weekly. On Linux it also builds the 4 packages with
`goreleaser release --snapshot --clean`, which publishes nothing, checks their
contents and asserts that `go.mod` and `go.sum` did not change.
