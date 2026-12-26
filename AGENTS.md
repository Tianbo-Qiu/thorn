# AGENTS.md

## Verification
- Before finishing changes, run `gofmt -w .`, `go vet ./...`, and `go test -race ./...`.

## Writing & Comments
- Keep prose and comments direct. Avoid em dashes and semicolons, and split long thoughts into short sentences.
- Wrap comments at ~80 columns. Write them with `//` as complete sentences focused on contracts and "why", never narrating obvious code.
- Use GoDoc syntax, not Markdown (no backticks or bold). Link symbols with `[Name]` and indent code blocks.
- Never add decorative section banners (`// === ... ===`), commented-out code, or diff-narration comments (`// fixed bug`, `// added check`).

## Git & Commits
- Never commit or push directly to `main`. Do work on a short-lived branch (`feat/...`, `fix/...`, `chore/...`).
- Keep `main` always green with linear history and one clean commit per increment (squash-merge or rebase/fast-forward).
- Use concise imperative subject lines (`add X`, `fix Y`), <= 72 chars.
- Include a short commit body (~72 col wrap) explaining "why" and key design choices, never repeating file-by-file diff details.
- Update `[Unreleased]` in `CHANGELOG.md` for user-facing changes.
- Triage PR review comments (Fix, Defer, or Accept/Skip) and reply to each thread starting with `🤖 tianbot` on its own first line.
- Do not add `Co-Authored-By` or AI attribution trailers.
