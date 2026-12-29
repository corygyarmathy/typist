# typist

An adaptive typing trainer with a Go backend and TUI client. The trainer
tracks per-key and per-ngram competency separately, generates lessons
targeted at your current weak points, and progressively introduces new
characters and ngram patterns as you improve.

> Status: under construction. See [`docs/architecture.md`](/docs/architecture.md)
> for the design and [`docs/adr/`](/docs/adr/) for the decisions behind it.

## Quickstart

Bring up the API and Postgres:

```bash
git clone https://github.com/corygyarmathy/typist
cd typist
docker compose -f deploy/docker/compose.yaml up
```

The API is now available at `http://localhost:8080`. Health check:

```bash
curl http://localhost:8080/healthz
```

Then, in another terminal, start the TUI (this needs Go 1.26+):

```bash
make tui
```

Press `ctrl+r` on the login screen to register. The password must be at least
eight characters. You stay logged in between runs until the token expires: it is
saved to `$XDG_STATE_HOME/typist/token.json`, or under `~/.local/state` if that
variable is not set.

The client connects to `http://localhost:8080`; set `TYPIST_API_URL` to use a
different server.

## Demo

![One lesson played end to end in the TUI](docs/demo.gif)

One lesson, start to finish: the server generates it from the keys this user
has unlocked, the client types it under force-correction, and the submission
comes back as a server-derived `34 wpm, 96.2% accuracy`. The competency behind
it moves in the same transaction.

The recording is `docs/demo.cast`; `make demo-gif` re-renders the gif from it.
It predates the login screen.

## What's interesting in here

- **[`internal/engine`](internal/engine)** - the adaptive engine. Pure
  functions, no I/O, heavily unit-tested. This is where the actual domain
  reasoning lives.
- **[`api/openapi.yaml`](api/openapi.yaml)** - API contract. Server
  interfaces are generated from this; handlers implement them.
- **[`docs/adr/`](docs/adr/)** - architecture decision records explaining
  the choices that aren't obvious from the code.

## Development

For reproducible dev tooling, use the Nix flake:

```bash
nix develop
make help
```

Without Nix you'll need Go 1.26+, `goose`, `sqlc`, `oapi-codegen`, and
`golangci-lint` on your `$PATH`. The Docker stack still works without
any of these.

### Making API requests by hand

[`api/bruno/`](api/bruno) is a [Bruno](https://www.usebruno.com/) collection
for exploring the API interactively - log in once and the JWT is captured for
subsequent requests. Open the folder in Bruno and pick the `Local` environment.
See [`api/bruno/README.md`](api/bruno/README.md) for the workflow.

## Architecture (TL;DR)

A Go modular monolith exposing a REST API consumed by a Bubble Tea TUI
client. Postgres for persistence; goose for migrations; sqlc for queries;
JWT for auth. Single binary, deployed via Docker or a NixOS module.

See [`docs/architecture.md`](docs/architecture.md) for the long version.

## Inspiration

- [Keybr](https://keybr.com)
- [Ngram Type](https://ranelpadon.github.io/ngram-type/)
- [Monkeytype](https://monkeytype.com)
- [typ.ing](https://typ.ing)
- [terminal.shop](https://terminal.shop)

## License

MIT
