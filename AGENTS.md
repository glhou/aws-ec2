# AGENTS.md

## Dependencies

- Never pin `github.com/charmbracelet/x/ultraviolet` (or bubbletea v2) to versions that create `tea_debug.log`. The old ultraviolet build (v0.0.0-20260413133134) had a debug `init()` writing that file; it was removed upstream.

## Code style

- Do not add comments to Go source files. Existing comments must be removed when touching a file.
- Run `gofmt` and `go build ./...` before committing.

## Commits

- Use `jj commit "<message>"` to commit. Do not use `git commit`.
