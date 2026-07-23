# golang-cli-template

A maintainable Go CLI template for cloud-native and remote API tools. Licensed
under the [MIT License](LICENSE).

## Requirements

- Go 1.26 or newer.

## Build & test

```sh
make build          # build with version info injected via -ldflags
make test           # go test ./...
make test-race      # go test -race ./...
make vet            # go vet ./...
make fmt-check      # gofmt check
make tidy-check     # go mod tidy -diff
make lint           # golangci-lint (requires golangci-lint installed)
```

`make build` injects `Version`, `Commit`, and `Date` via `-ldflags -X` into
`internal/version`. Override them on the command line, e.g.
`make build VERSION=v1.0.0 COMMIT=$(git rev-parse --short HEAD) DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)`.

## Run

```sh
go run ./cmd/golang-cli-template version
go run ./cmd/golang-cli-template config view
go run ./cmd/golang-cli-template namespace show --show-source
```

The CLI reads its optional configuration from the platform configuration
directory, or from `--config` / `GOLANG_CLI_TEMPLATE_CONFIG`. Run `--help` on
any command to inspect the supported flags and environment overrides.

## Configuration

Configuration is optional — the CLI can run on flags and environment alone.
The config path resolves in this order:

1. `--config <path>` (error if the file is missing)
2. `GOLANG_CLI_TEMPLATE_CONFIG` (error if the file is missing)
3. `<user config dir>/golang-cli-template/config.yaml` (empty config if missing)

Example `config.yaml`:

```yaml
version: 1
current-context: dev

defaults:
  endpoint: https://api.example.com
  namespace: default

contexts:
  - name: dev
    endpoint: https://dev.example.com
    user: alice
    namespace: development
  - name: prod
    endpoint: https://prod.example.com
    user: alice
    namespace: production
```

`namespace show` resolves a value across five layers, highest precedence first:

```
--namespace flag  >  GOLANG_CLI_TEMPLATE_NAMESPACE  >  selected context  >  config defaults  >  built-in default
```

## Environment variables

All variables use the `GOLANG_CLI_TEMPLATE_` prefix (renamed with the binary).

| Variable | Purpose |
|---|---|
| `GOLANG_CLI_TEMPLATE_CONFIG` | Path to the config file. |
| `GOLANG_CLI_TEMPLATE_CONTEXT` | Select a named context. |
| `GOLANG_CLI_TEMPLATE_NAMESPACE` | Override the resolved namespace. |
| `GOLANG_CLI_TEMPLATE_ENDPOINT` | Override the endpoint. |
| `GOLANG_CLI_TEMPLATE_USER` | Override the user. |
| `GOLANG_CLI_TEMPLATE_LOG_LEVEL` | `debug` / `info` / `warn` / `error` (default `warn`). |
| `GOLANG_CLI_TEMPLATE_NO_PROMPT` | Disable interactive prompts. |
| `GOLANG_CLI_TEMPLATE_FORCE_TTY` | Force terminal-style output (does not enable prompts). |
| `GOLANG_CLI_TEMPLATE_TELEMETRY` | Enable OTel trace export. |

Telemetry is off by default. When enabled, standard OpenTelemetry variables
(`OTEL_EXPORTER_OTLP_*`, `OTEL_SERVICE_NAME`, `OTEL_SDK_DISABLED`) configure
the exporter. Trace initialization failures degrade to no-op and never block
a command.

## Rename the template

From a clean working tree, run:

```sh
script/rename my-cli github.com/example/my-cli
```

This updates the module path, binary name, environment-variable prefix, and
the `cmd/<binary>` entrypoint directory. Review the resulting diff before
committing.
