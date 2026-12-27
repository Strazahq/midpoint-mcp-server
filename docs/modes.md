# Personal mode and shared mode

The server has two modes. The mode decides which midPoint user each call runs as.

Personal mode is the default. You run the server on your own machine, your MCP
client starts it over stdio, and it signs in to midPoint with your own credentials.
midPoint sees you because the server signs in as you. No identity provider is
involved.

Shared mode serves many people from one server over HTTP. Each request carries an
OpenID Connect (OIDC) access token. The server validates the token, finds the
matching midPoint user and runs the call as that user through a service account.
midPoint sees the real person behind every request.

| | Personal mode | Shared mode |
| --- | --- | --- |
| Who it serves | One person | Many people |
| Transport | stdio, or HTTP on the local machine only | HTTP on any address |
| midPoint login | The person's own | A service account that acts as each caller |
| midPoint runs each call as | The configured login | The user matched to the request's token |
| Identity provider | None | Any OIDC provider, such as Keycloak or Microsoft Entra ID |
| Required settings | `MIDPOINT_URL`, `MIDPOINT_USERNAME`, `MIDPOINT_PASSWORD` | The same three, plus `MIDPOINT_MCP_OIDC_ISSUER` and `MIDPOINT_MCP_OIDC_AUDIENCE` |

Shared mode needs both the issuer and audience settings and the `--http` flag.
Over stdio the server always runs in personal mode, and without the two OIDC
settings the token code never runs.

Personal mode assumes the credentials belong to the person using the assistant. If
you run it with a shared technical account instead, for example when a gateway
starts one server process per session, midPoint answers for that account. Tools
such as `list_my_team` and `list_work_items` then describe the account, not the
person reading the answer. The `whoami` tool always says which identity the server
acts as. Set `identity.credentialIsShared` in the [settings file](configuration.md#the-settings-file)
to make the self-scoped tools refuse instead of answering. Shared mode is the real
fix, because each request then carries the caller's own identity.

## Set up shared mode

Read [docs/misconfigurations.md](misconfigurations.md) before you start the
server in step 4. It lists the configuration mistakes that let one person act as
another in midPoint.

1. In your identity provider, make the access tokens meant for this server carry an
   audience (`aud`) of your choice, for example `midpoint-mcp`.
   [docs/identity-providers.md](identity-providers.md) shows how for common
   providers. [examples/keycloak.env](../examples/keycloak.env) and
   [examples/entra.env](../examples/entra.env) are annotated starting points.
2. In midPoint, create a service account for the server. Give it a role based on
   [examples/role-mcp-rs-service.xml](../examples/role-mcp-rs-service.xml), after
   replacing its placeholder archetype oids with the archetypes of the users it may
   act for, in both places it lists them. The server also looks users up as this
   account, so the role carries one read authorization, limited to those
   archetypes and the items the server matches on. Add your correlation attribute to
   it if that is not `name`. Apart from that read, the role holds only REST entry
   actions and `#proxy`: every tool call runs on the person's own midPoint rights.
   [docs/authorization.md](authorization.md#let-the-service-account-find-users)
   explains each grant. Run the correlation check in
   [Verify a deployment](authorization.md#verify-a-deployment) after importing.
3. Make sure every person matches exactly one midPoint user. With the default
   settings, the token's `preferred_username` must equal the user's `name`. The
   server first tries the token's `sub` against a user item called `externalId`, but
   midPoint 4.10's standard user schema has no such item, so on a stock deployment
   that first search never matches. Each person also needs midPoint authorizations
   of their own, such as the built-in End user role, because every call runs as
   them.
4. Start the server:

   ```sh
   export MIDPOINT_URL=https://midpoint.example.com/midpoint
   export MIDPOINT_USERNAME=mcp-service
   export MIDPOINT_PASSWORD='<service-account-password>'
   export MIDPOINT_MCP_OIDC_ISSUER=https://idp.example.com/realms/corp
   export MIDPOINT_MCP_OIDC_AUDIENCE=midpoint-mcp
   midpoint-mcp-server --http 0.0.0.0:3001
   ```

   This minimal example keeps the default correlation, which fits people in the
   Keycloak setup in [docs/identity-providers.md](identity-providers.md). On
   Microsoft Entra ID the default claim is unsafe, so use the settings in
   [examples/entra.env](../examples/entra.env) instead. The startup log line says
   `resource-server mode (OIDC bearer)`.
5. Check it. `curl -i -X POST http://localhost:3001/mcp` must answer `401`, because
   it carries no token. Then put a TLS-terminating proxy in front of the server, as
   [HTTP transport](install.md#http-transport) explains, connect your MCP client or gateway to
   the proxy's `https://` address for `/mcp` with a person's access token, and call
   `whoami`. It names that person and says `resource-server mode`.

The client or gateway in front of the server gets the access token from your
identity provider and sends it as `Authorization: Bearer <token>` on every request.
The server only validates tokens, so it needs no client secret. It does not publish
OAuth protected-resource metadata, so it cannot point a client to the identity
provider by itself.

## How shared mode decides who is calling

On every HTTP request, shared mode answers four questions in order. A request that
fails one of the first three gets HTTP `401` and never reaches a tool. No tool
argument can change who the caller is.

1. Is the token signed by the identity provider you trust? At startup the server
   reads the provider's discovery document for `MIDPOINT_MCP_OIDC_ISSUER`, and it
   refuses to start if it cannot. On each request it checks the token's signature
   against the provider's published keys, checks that the `iss` claim equals the
   configured issuer exactly, and checks that the token has not expired. Only
   asymmetric signatures (RSA, ECDSA, RSA-PSS and EdDSA) are accepted, and a token
   without an expiry is refused.
2. Was the token issued for this server? Its `aud` claim must contain
   `MIDPOINT_MCP_OIDC_AUDIENCE`. A valid token that the provider issued for another
   application fails here.
3. Which midPoint user is it? The server first looks for a user whose `externalId`
   equals the token's `sub`. midPoint 4.10's standard user schema has no
   `externalId` item, so on a stock deployment this search fails and the server
   moves on without reporting it. If the first search fails or finds no single
   user, the server looks for a user whose correlation attribute (`name` by default)
   equals the token's correlation claim (`preferred_username` by default). If
   neither lookup finds exactly one user, the request is refused. The lookup runs as
   the service account, without impersonation, so that account needs read access to
   the users it may match. Tokens that an agent or a service obtains for itself
   follow a stricter path, set up with the two `MIDPOINT_MCP_OIDC_CLIENT_*` settings.
4. What may that user do? The server calls midPoint as the service account and adds
   the header `Switch-To-Principal: <user-oid>`, so midPoint runs the call as the
   matched user. midPoint decides with its own authorizations. The service account
   needs REST access to the endpoints the tools use and the `#proxy` authorization,
   scoped to the users it may act for. The user needs the authorizations for the
   operation itself. The server grants nothing of its own, and midPoint's approvals
   and audit records name the real person.

[docs/identity-providers.md](identity-providers.md) covers provider setup,
correlation and agent tokens in depth. [docs/authorization.md](authorization.md)
covers the service account's role and the reason for each grant.
[docs/misconfigurations.md](misconfigurations.md) lists the configuration
mistakes that break security and how to spot them.

## Let a gateway list tools before sign-in

Some gateways and catalogs list a server's tools before any user has signed in. In
shared mode that request normally gets `401`. Setting
`MIDPOINT_MCP_ANONYMOUS_DISCOVERY=true` lets a caller without a token use exactly
these methods: `initialize`, `notifications/initialized`, `ping`, `tools/list`,
`resources/list`, and `resources/read` for a `ui://midpoint/` address.

A tokenless caller gets only static content: tool names, descriptions, input
schemas and the view templates, the same for everyone. None of these methods
reaches midPoint. These rules apply:

- A request with any `Authorization` header is always verified, whatever it asks
  for. Verification is what binds a session to a user.
- A JSON-RPC batch goes without a token only when every message in it is one of the
  methods above. One `tools/call` in the batch makes the whole request need a token.
- A body that does not parse, or is larger than 64 KiB, needs a token.
- A session opened without a token still accepts a later `tools/call` with a token,
  and that call runs as the token's user.
- The `ping` method above is the protocol ping. The `ping` tool, which calls
  midPoint, is reached through `tools/call` and needs a token.

The setting is off by default and does nothing outside shared mode. When it is on,
the startup log line says `anonymous discovery ON`. It is the only part of the
server that a network caller can reach without a token, so turn it on only when a
gateway needs it.
