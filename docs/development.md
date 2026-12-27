# Build, test and release

## Build and test

- `go test ./...` runs the unit tests against recorded REST responses. It needs no
  midPoint.
- `go test -tags=integration ./...` adds live tests against a real midPoint, such as
  a 4.11 container. They read the `MIDPOINT_*` variables and skip when those are
  unset.
- `node test/views/run.mjs` checks a view document in headless Chromium. It needs
  Node 18 or later and Playwright, as [test/views/README.md](../test/views/README.md)
  explains.
- CI runs `gofmt`, `go vet` and the unit tests on pushes to `main` and on pull
  requests. When `deploy/kubernetes` changes, another workflow renders the
  manifests and validates them with kubeconform. Pushing a tag such as `v1.2.3`
  runs the same checks and publishes the release described in
  [Check a release](install.md#check-a-release). The release is refused unless
  `CHANGELOG.md` has a non-empty section headed `## [1.2.3]`, and that section
  becomes the release notes.

## Version numbers

The server's own version is its git tag, written `vMAJOR.MINOR.PATCH`, and it
follows [semantic versioning](https://semver.org). `--version` prints it, and the
server reports it to MCP clients as its version in the `initialize` result and in
the `server` field of the view tools' results. A binary built from source without
the release's build flags reports `0.0.1-dev`, and an image built without
`--build-arg VERSION=<tag>` reports `docker`. Image tags leave out the `v`, so
release `v1.2.3` is the image tag `1.2.3`.

The MCP protocol revision is separate from the server's version. It is named by a
date, such as `2025-06-18`, and the official MCP Go SDK negotiates it with each
client during `initialize`. The server uses go-sdk v1.6.1, which supports the
revisions from `2024-11-05` to `2025-11-25`. It answers with the client's revision
when it supports that one, and with `2025-11-25` otherwise.
