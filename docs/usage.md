# Usage

## Quick Start

Copy the example config for local development (gitignored):

```sh
cp config.example.toml config.local.toml
```

Export the API key variable referenced by `api_key_env` in your config, then run:

```sh
go run ./cmd/thorn "hello"
```

## Configuration

Settings resolve in increasing precedence:

1. Optional config file: `./config.local.toml`, then `~/.config/thorn/config.toml` (respects `XDG_CONFIG_HOME`), or an explicit `-config` / `THORN_CONFIG` path.
2. Environment variables: `THORN_PROVIDER`, `THORN_BASE_URL`, `THORN_API_KEY`, `THORN_MODEL`.
3. CLI flags: `-config`, `-provider`, `-base-url`, `-api-key`, `-model`.

Switch named providers for a single call:

```sh
go run ./cmd/thorn -provider remote "hello"
```

Or run without any config file (replace `YOUR_MODEL` with your model name):

```sh
go run ./cmd/thorn -base-url http://127.0.0.1:8000/v1 -model YOUR_MODEL "hello"
```
