## Summary

Describe the change and link any related issue.

## Checklist

- [ ] Commit messages follow Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:`).
- [ ] `gofmt -l .` produces no diff.
- [ ] `go vet ./...` passes.
- [ ] `go test -short -race ./...` passes.
- [ ] If `cmd/` was modified, `cd cmd && go test -race ./...` passes and root `go.mod` remains stdlib-only.
- [ ] Public API changes are reflected in `docs/endpoints.md` and relevant docs.
