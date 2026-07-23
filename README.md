# golang-cli-template

A maintainable Go CLI template for cloud-native and remote API tools.

## Run

```sh
go run ./cmd/golang-cli-template version
go run ./cmd/golang-cli-template config view
go run ./cmd/golang-cli-template namespace show --show-source
```

The CLI reads its optional configuration from the platform configuration
directory, or from `--config` / `GOLANG_CLI_TEMPLATE_CONFIG`. Run `--help` on
any command to inspect the supported flags and environment overrides.

## Rename the template

From a clean working tree, run:

```sh
script/rename my-cli github.com/example/my-cli
```

This updates the module path, binary name, environment-variable prefix, and
the `cmd/<binary>` entrypoint directory. Review the resulting diff before
committing.
