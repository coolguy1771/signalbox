# Signalbox

One API over the tools that build, release and run software. This repository holds
the contracts: the design, the API specifications and the Go code generated from them.

| Repository | Contents |
|---|---|
| `signalbox` | Design, specifications, generated Go packages, development stack |
| `signalbox-sdk` | Worker runtime for adapters, telemetry, profiling, conformance checks |
| `signalbox-core` | Consumer, administration and worker APIs, dispatcher, migrations |
| `signalbox-adapter-jenkins` | Jenkins adapter |
| `signalbox-adapter-github` | GitHub adapter |

Dependencies point one way: `signalbox` ← `signalbox-sdk` ← core and adapters. An
adapter never imports core.

Clone the repositories side by side. Until the modules are published, each `go.mod`
finds its siblings through a `replace` directive.

## Layout

- `docs/design.md`: the design
- `docs/security/owasp.md`: how the code follows the OWASP cheat sheets
- `api/{consumer,admin,worker}/openapi.yaml`: the source of truth for each API
- `api/events/asyncapi.yaml`: events
- `deploy/`: development stack
- `default.json`: Renovate settings that every repository extends

After you change a specification, run `make generate`. An operation that core does
not implement yet answers `501` through the generated `Unimplemented` type, so a new
operation never breaks the build.

## Development

```sh
make          # lint, test, vulnerability check
make dev-up   # PostgreSQL :5432, Grafana :3000, OTLP :4317 and :4318, Pyroscope :4040
```

See the README of `signalbox-core` for how to run the services.

## Release

This repository and `signalbox-sdk` are libraries, so a tag such as `v0.1.0` is the
whole release. Tag `signalbox` first and then `signalbox-sdk`. After that, replace the
`replace` directives in the other repositories with the tagged versions.
