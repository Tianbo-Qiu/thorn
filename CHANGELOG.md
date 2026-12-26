# Changelog

All notable changes to Thorn are documented in this file.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Non-streaming chat completions against OpenAI-compatible endpoints.
- Provider configuration via optional `~/.config/thorn/config.toml` or an
  explicit `-config` / `THORN_CONFIG` path, with environment variable and CLI
  flag overrides.
- One-shot CLI invocation (`thorn [flags] <prompt>`).
