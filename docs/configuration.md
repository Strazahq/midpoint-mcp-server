# Configuration

All settings are environment variables, plus one optional settings file.
Credentials are read from the environment only, and the server never writes them to
disk, logs or tool output. A true/false setting is on only when its value is
`true`, in any letter case.

## Settings for both modes

| Variable | Default | What it does |
| --- | --- | --- |
| `MIDPOINT_URL` | required | The midPoint deployment root, such as `https://midpoint.example.com/midpoint`. The server appends `/ws/rest/...` to it. |
| `MIDPOINT_USERNAME` | required | The midPoint login the server signs in with. In personal mode it is the person's own. In shared mode it is the service account. |
| `MIDPOINT_PASSWORD` | required | The password for that login. |
| `MIDPOINT_INSECURE_TLS` | `false` | `true` skips TLS certificate checks on the connection to midPoint. Use it only for test instances with self-signed certificates. It does not apply to the identity provider. |
| `MIDPOINT_MCP_ALLOW_WRITES` | `false` | `true` lets the write tools change midPoint. Otherwise each write tool returns a dry-run preview of the REST call it would send. |
| `MIDPOINT_MCP_CONFIG` | unset | Path to the optional [settings file](#the-settings-file). |

## Settings for shared mode

| Variable | Default | What it does |
| --- | --- | --- |
| `MIDPOINT_MCP_OIDC_ISSUER` | unset | The issuer URL, exactly as the `iss` claim of your tokens has it. Set together with the audience, it turns on shared mode. |
| `MIDPOINT_MCP_OIDC_AUDIENCE` | unset | The value the token's `aud` claim must contain. Set it together with the issuer. |
| `MIDPOINT_MCP_OIDC_DISCOVERY_URL` | the issuer's well-known path | The full URL of the provider's discovery document, used exactly as given. Use it when the server reaches the provider at another address than the issuer in the tokens, such as inside a container network. The document must still name the configured issuer, and tokens are still checked against it. |
| `MIDPOINT_MCP_OIDC_CORRELATION_CLAIM` | `preferred_username` | The token claim matched against the correlation attribute when the token's `sub` matches no `externalId`. On a stock midPoint 4.10 this is the match that decides, because the `externalId` search finds nobody. |
| `MIDPOINT_MCP_OIDC_CORRELATION_ATTRIBUTE` | `name` | The midPoint user attribute that claim is matched against, such as `emailAddress` or `extension/badgeId`. Letters, digits and `/` only. |
| `MIDPOINT_MCP_OIDC_CLIENT_CORRELATION_CLAIM` | unset | A claim that only an OAuth client's own token carries, such as `client_id` on Keycloak. A token with this claim is matched by the claim's value on the user's `name`. Set it together with the archetypes. |
| `MIDPOINT_MCP_OIDC_CLIENT_ARCHETYPES` | unset | Comma-separated archetype oids. A client's own token only runs as a midPoint user that holds one of them, for the `externalId` match too. |
| `MIDPOINT_MCP_ANONYMOUS_DISCOVERY` | `false` | `true` lets a caller without a token open a session, list tools and read the view templates. Every tool call still needs a token. See [Let a gateway list tools before sign-in](modes.md#let-a-gateway-list-tools-before-sign-in). |

The server refuses to start, with a message that names the setting to fix, when:

- a required variable is missing,
- only one of the issuer and the audience is set,
- only one of the two `MIDPOINT_MCP_OIDC_CLIENT_*` settings is set,
- the discovery URL is set without the issuer, carries a user name or password, or
  is not an absolute http or https URL,
- the correlation attribute or an archetype oid holds characters that are not safe
  in a midPoint query,
- the settings file cannot be read or fails validation.

## The settings file

`MIDPOINT_MCP_CONFIG` points at a JSON file of non-secret settings for things the
server cannot guess, such as how your deployment models org structure. Credentials
are never read from it. Every key is optional. Keys that start with `//` are
comments and are ignored. Any other unknown key stops the server at startup, so a
typo cannot silently keep a default.
[examples/midpoint-mcp.config.json](../examples/midpoint-mcp.config.json) is an
annotated copy with every default.

| Key | Default | What it does |
| --- | --- | --- |
| `identity.credentialIsShared` | `false` | `true` declares `MIDPOINT_USERNAME` a shared technical account. In personal mode the self-scoped tools then refuse instead of answering for that account: the three team tools, `list_my_requests`, `list_work_items`, `decide_work_item` and `cancel_request`. |
| `team.orgSource` | `parentOrgRef` | Where a user's org links come from: `parentOrgRef` (midPoint's computed membership), `assignment` (org assignments only), `fallback` (`parentOrgRef`, then assignments when that is empty) or `both`. |
| `team.managerRelation` | `manager` | The relation local part that marks an org manager. Write `manager`, not `org:manager`. |
| `team.memberRelation` | `default` | The relation local part that marks plain membership, used when searching an org for members. |
| `team.orgOids`, `team.orgNames` | empty, meaning all orgs | Which of the user's orgs count as their team. A match on either list counts, and names match in any letter case. |
| `requests.requireRequestable` | `true` | `request_role` refuses roles that midPoint does not flag `requestable`. Without it, a request for such a role would grant it outright, because midPoint opens an approval case only where a policy matches. |

## Request fields

There are no field settings. A request offers every field midPoint's own
Request access page would: the assignment extension items of midPoint's schema.
The server reads them once at startup, as its own account and without
impersonation, from `GET /ws/rest/schemas` and `GET /ws/schema`, together with
the lookup tables their choice lists name. It needs model read on `SchemaType`
and `LookupTableType`, `model-3#getExtensionSchema`, and the REST actions
`getObjects` and `getExtensionSchema`; `examples/role-mcp-rs-service.xml` has
them. Without them the server starts with a warning and requests carry no
fields. Restart the server after a schema change.

- **Types.** Text, yes/no, whole and decimal numbers, dates, dates with a time,
  choice lists (an enumeration or a lookup table), and fields with several
  values. A reference or a structured value can't be filled here; the dialog
  says midPoint's own page also asks for it.
- **Required.** The schema's `minOccurs` marks a field required, as on
  midPoint's page. midPoint itself doesn't check it, so the server does.
- **Who must fill what is midPoint's call.** midPoint checks a request against
  the person's authorizations and its policy rules on Send, the same as for
  its own page. When it refuses, the person sees midPoint's reason, such as a
  policy rule's own message.
- **Approvers** see every field a request carries, labelled, and the comment
  typed in midPoint's own page when midPoint lets them read the case's events.

What midPoint's REST API can't do, so this server doesn't either: tell which
fields a particular person may fill before Send, offer a relation other than
member, preview conflicting roles before Send, or carry the comment of
midPoint's own Request access page. midPoint still enforces all of these on
Send.

`requests.formItems` and `requests.justificationItem` from 0.5 are ignored, with
a warning.

## The request access preview

midPoint can let each person request different roles, for different people,
with different relations and fields. Its own Request access page asks midPoint
internally; REST can't ask. So the server works it out from the same source:
the request rules (`#assign` authorizations) of the roles the person holds.

1. It reads the person's record, as the person, for their memberships.
2. It reads those roles' rules **as the server's own account**, which needs one
   narrow read: `name`, `displayName`, `authorization`, `lifecycleState`,
   `activation` and `delegable` of roles, orgs, services and archetypes
   (`examples/role-mcp-rs-service.xml`, "read-request-rules"). Definitions,
   not people's data. Nothing is cached.
3. It asks midPoint, as the person, which roles and people each rule names.
4. It offers a role when a rule allows it and none denies it, and names those
   rules ("End user › assign-requestable-roles"), so anyone can check the
   offer against midPoint's configuration.

Relations other than member are offered only where a rule names them; a rule
without a relation means member here, as on midPoint's page, although
midPoint's server would accept any. Where the server can't evaluate a rule
exactly (a script in a filter, an unusual selector), it shows more and says
so; midPoint decides on submit, as always. Without the grant, or in personal
mode, the dialog lists the roles flagged requestable, as before.
