# AGENTS.md — plugin-example-command

Standalone plugin repo for the `examplecommand` capability
(`subcommand:examplecommand`) — the reference out-of-tree subcommand plugin. The
plugin is a Go module at `candy/plugin-example-command/` (module path
`github.com/opencharly/plugin-example-command/candy/plugin-example-command`); the
root `charly.yml` only declares `discover: candy` so the repo is a project and
its candy is scanned.

Canonical files:

- `candy/plugin-example-command/charly.yml` — the `plugin-example-command:`
  candy entity (`plugin:` block, `plan:` check).
- `candy/plugin-example-command/plugin.go` — the typed server (`NewServer()` +
  `NewMeta()` + `CliMain`/`runCommand`).
- `candy/plugin-example-command/schema/examplecommand.cue` — the served
  declaration surface.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.
- `README.md` — user overview only; never agent guidance.

## Load these skills first (C0)

- `/charly-internals:plugin` — the plugin authoring reference: the `plugin:`
  block, the method-table roles (incl. `subcommand`), the per-plugin
  CUE-schema contract, placement. Load before touching the server or schema.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...` in `candy/plugin-example-command/` — compile the plugin
  module.
- `go test ./...` in `candy/plugin-example-command/` — the plugin's Go tests
  (`schema_serve_test.go`, `run_test.go`).
- `charly box validate` at the repo root — the structural check (the candy +
  `plugin:` block, CUE schema).
- The merge gate is the **org-wide** `charly/pr-validator` (required check
  `validate / validate`, defined in `opencharly/.github`); this repo has **no**
  per-repo candy gate.
- The full `charly examplecommand` end-to-end is exercised by the Go e2e + the
  fresh disposable proof (C11), not by the candy's build-context `plan:` check.

## Modify this repo

- Edit the `plugin-example-command:` candy entity, the Go source, and
  `schema/examplecommand.cue` **together**.
- The command serves the `run` row over the method-table service; keep the
  in-process `NewServer()` and the out-of-process `cmd/serve` entrypoint on the
  same server, and `CliMain` consistent with `runCommand`.

## Landing

- PR-only. Every change lands through a pull request; the org-required
  `charly/pr-validator` validates the diff and body and arms native auto-merge on
  PASS. Direct pushes to `main` are blocked.
- History is `git log`: one squash commit per PR, whose message is the PR title and
  body, at its CalVer tag.
- The authoritative rulebook is the umbrella `AGENTS.md` in
  `opencharly/opencharly` and `charly/AGENTS.md` in the charly repo. Do not
  restate its rules here.
