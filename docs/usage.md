# Usage

## Quick Start

Copy the example config to your user config directory:

```sh
mkdir -p ~/.config/thorn
cp config.example.toml ~/.config/thorn/config.toml
```

Export the API key variable referenced by `api_key_env` in your config, then run:

```sh
go run ./cmd/thorn "hello"
```

For a repo-local development config (gitignored), copy `config.example.toml` to
`config.local.toml` and pass it explicitly via `-config` or `THORN_CONFIG`:

```sh
cp config.example.toml config.local.toml
go run ./cmd/thorn -config config.local.toml "hello"
```

## Configuration

Settings resolve in increasing precedence:

1. Optional config file: `~/.config/thorn/config.toml` (respects `XDG_CONFIG_HOME`), or an explicit `-config` / `THORN_CONFIG` path. Working-directory files are never auto-loaded.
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
