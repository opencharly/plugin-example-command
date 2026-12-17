# plugin-example-command

The reference **subcommand-class** plugin (`subcommand:examplecommand`) — a plugin
that contributes a real top-level CLI verb to charly.

The plugin serves the `run` row of the one method-table service: the first terminal
frame carries `#RunInput{config}` with `{"args": [...]}`, and the command prints the
joined args to stdout. It does one observable thing: print the joined args, so a
test can assert the command ran, received its args, and reached a real stdout.
Both placements share the same server (`NewServer()`): compiled into charly in
process, or served out of process from `cmd/serve`.

## What it provides

| Capability | Surface |
|---|---|
| `subcommand:examplecommand` | the `charly examplecommand <args…>` CLI verb |

It is the subcommand-class companion of the verb-class `plugin-example-external`.

## How to use it

Compose the plugin candy, then invoke the command:

```
charly examplecommand hello world
# prints: hello world
```

## Layout

- `candy/plugin-example-command/` — the plugin module: `plugin.go` (the typed
  `CharlyServer` row + `NewServer()`/`NewMeta()` + `CliMain`/`runCommand`),
  `schema/examplecommand.cue` (the served declaration surface),
  `params/cue_types_gen.go`, `cmd/serve/main.go`.
- `charly.yml` — the root project manifest (`discover: candy`).
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.

## Related

- Owning skill: `/charly-internals:plugin` — the plugin/provider model (incl. the
  `command` class). This candy carries no `skill:` entity of its own; the gap is
  tracked in
  [opencharly/opencharly#291](https://github.com/opencharly/opencharly/issues/291).
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
