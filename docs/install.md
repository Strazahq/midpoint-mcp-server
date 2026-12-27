# Install and connect

In the examples below, replace the `example.com` addresses and every value in angle
brackets, such as `<service-account-password>`, with your own.

## Get the binary

Download the archive for your platform from this repository's
[GitHub releases](https://github.com/strazahq/midpoint-mcp-server/releases).
Releases are built for Linux and macOS on amd64 and arm64, and for Windows on
amd64. [Check a release](#check-a-release) lists the files a release carries and
shows how to verify them. To build it yourself you need Go 1.25 or later:

```sh
CGO_ENABLED=0 go build -o midpoint-mcp-server .
```

`midpoint-mcp-server --version` prints the version, as [Versions](development.md#version-numbers)
explains.

## Check a release

Each release carries these files, where `<tag>` is the release tag, such as
`v1.2.3`:

- `midpoint-mcp-server_<tag>_<os>_<arch>.tar.gz` for `linux` and `darwin` on
  `amd64` and `arm64`, and `midpoint-mcp-server_<tag>_windows_amd64.zip`. Each
  archive holds the binary, `README.md`, `LICENSE` and `CHANGELOG.md`.
- SPDX SBOMs in JSON: `midpoint-mcp-server_<tag>_binaries.spdx.json` for the
  binaries, and `midpoint-mcp-server_<tag>_image_linux_amd64.spdx.json` and
  `midpoint-mcp-server_<tag>_image_linux_arm64.spdx.json` for the container image.
- `midpoint-mcp-server-kubernetes.yaml`, the manifests from
  [deploy/kubernetes](../deploy/kubernetes/README.md) with the image pinned to the
  release's version.
- `checksums.txt`, the SHA-256 sum of each file above, and
  `checksums.txt.sigstore.json`, its signature bundle.

The release workflow signs `checksums.txt` and the
[container image](#docker) with cosign's keyless signing, so no key is published.
The signing certificate names this repository's release workflow and the tag it
ran for. Verify the signatures with cosign 3 or later. For the downloads, run this in the
directory that holds them:

```sh
cosign verify-blob checksums.txt \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github\.com/Strazahq/midpoint-mcp-server/\.github/workflows/release\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
sha256sum --ignore-missing -c checksums.txt
```

For the image, where `<version>` is the release version without its `v`, such as
`1.2.3`:

```sh
cosign verify ghcr.io/strazahq/midpoint-mcp-server:<version> \
  --certificate-identity-regexp '^https://github\.com/Strazahq/midpoint-mcp-server/\.github/workflows/release\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

GitHub also holds a build provenance attestation for each archive, each binary
and the image. `gh attestation verify <file> --repo strazahq/midpoint-mcp-server`
checks one file, and the same command with
`oci://ghcr.io/strazahq/midpoint-mcp-server:<version>` in place of the file checks
the image.

## Personal mode in three steps

1. Add the server to your MCP client. For Claude Desktop, put this in
   `claude_desktop_config.json`:

   ```json
   {
     "mcpServers": {
       "midpoint": {
         "command": "<install-dir>/midpoint-mcp-server",
         "env": {
           "MIDPOINT_URL": "https://midpoint.example.com/midpoint",
           "MIDPOINT_USERNAME": "<your-midpoint-login>",
           "MIDPOINT_PASSWORD": "<your-midpoint-password>"
         }
       }
     }
   }
   ```

2. Restart the client.
3. Ask the assistant to run the `whoami` tool. It answers with your midPoint login
   and says `personal mode`.

The write tools only return a dry-run preview until you add
`"MIDPOINT_MCP_ALLOW_WRITES": "true"` to `env`. The client's configuration file now
holds your password, so keep it private.

## VS Code

Claude Desktop is shown in [Personal mode in three steps](#personal-mode-in-three-steps).
VS Code uses the same shape in `.vscode/mcp.json` or your user-level `mcp.json`.
Keep a file that holds a password out of version control.

```json
{
  "servers": {
    "midpoint": {
      "command": "<install-dir>/midpoint-mcp-server",
      "env": {
        "MIDPOINT_URL": "https://midpoint.example.com/midpoint",
        "MIDPOINT_USERNAME": "<your-midpoint-login>",
        "MIDPOINT_PASSWORD": "<your-midpoint-password>"
      }
    }
  }
}
```

## Docker

Each release publishes an image for linux/amd64 and linux/arm64 as
`ghcr.io/strazahq/midpoint-mcp-server`. Its tags are the release version without
the `v`, such as `1.2.3`, the minor version, such as `1.2`, and `latest`.
[Check a release](#check-a-release) shows how to verify its signature. To build
the image yourself instead:

```sh
docker build -t midpoint-mcp-server .
```

The image is `scratch` with only the static binary and CA certificates, and it runs
as the unprivileged user 65534. A `-e NAME` with no value passes that variable from
your shell, which keeps the password off the command line. The examples below use
the published image, where `<version>` is a release version such as `1.2.3`. For an
image you built yourself, use `midpoint-mcp-server` in its place.

Personal mode over stdio needs `-i` to keep stdin open:

```sh
docker run --rm -i \
  -e MIDPOINT_URL=https://midpoint.example.com/midpoint \
  -e MIDPOINT_USERNAME \
  -e MIDPOINT_PASSWORD \
  ghcr.io/strazahq/midpoint-mcp-server:<version>
```

Shared mode over HTTP passes the flags after the image name:

```sh
docker run --rm -p 3001:3001 \
  -e MIDPOINT_URL=https://midpoint.example.com/midpoint \
  -e MIDPOINT_USERNAME \
  -e MIDPOINT_PASSWORD \
  -e MIDPOINT_MCP_OIDC_ISSUER=https://idp.example.com/realms/corp \
  -e MIDPOINT_MCP_OIDC_AUDIENCE=midpoint-mcp \
  ghcr.io/strazahq/midpoint-mcp-server:<version> --http 0.0.0.0:3001
```

If the container reaches the identity provider under another host name than the
issuer in the tokens, set `MIDPOINT_MCP_OIDC_DISCOVERY_URL` to the discovery
document's address on that network. To use a settings file, mount it and point
`MIDPOINT_MCP_CONFIG` at it, for example
`-v "$PWD/midpoint-mcp.config.json:/config.json:ro" -e MIDPOINT_MCP_CONFIG=/config.json`.
The file must be readable by user 65534. Personal mode over HTTP can only bind a
loopback address, so inside a container it needs host networking (`--network host`).

## Kubernetes

[deploy/kubernetes/README.md](../deploy/kubernetes/README.md) runs shared mode on
Kubernetes with plain manifests. They run one hardened replica that reads its
settings from a Secret named `midpoint-mcp-server`, which you create, and include
an example Ingress that terminates TLS. Each release also attaches `midpoint-mcp-server-kubernetes.yaml`,
the same manifests with the image pinned to that release's version.

## HTTP transport

`--http <address>` serves the streamable HTTP transport at the path `/mcp` instead
of stdio:

```sh
midpoint-mcp-server --http :3001   # serves http://127.0.0.1:3001/mcp
```

An address without a host binds `127.0.0.1`, and a bare port such as `3001` works
too. In personal mode the server refuses to start on an address that is not a
loopback address or `localhost`. Without per-request authentication, anyone who
reached it would act as the configured login, and no flag overrides this. In
shared mode every request needs a valid token, so any address is allowed.

The server speaks plain HTTP and has no TLS settings. Put a TLS-terminating proxy
in front of it whenever it listens beyond the local machine, so access tokens never
travel in clear text.
