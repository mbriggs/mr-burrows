# Mr. Burrows

Mr. Burrows is a Go build cache tool for developers working across Git worktrees.
The project lives in `mr-burrows` and installs a command called `burrows`.

## Install from this checkout

```sh
go install ./cmd/burrows
burrows status
```

Run `burrows status` in a worktree to see the active Go version, build cache,
cache program and default build flags as JSON. It reads these settings from
`go env`. It does not change Go settings or prune the cache.
