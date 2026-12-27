<h1 align="center">midPoint MCP Server</h1>

<p align="center">
  <strong>Use Evolveum midPoint from your AI assistant.</strong><br>
  Every call runs as a real midPoint user, so midPoint's own rules decide.
</p>

<p align="center">
  <a href="https://github.com/Strazahq/midpoint-mcp-server/actions/workflows/ci.yml"><img alt="CI status" src="https://github.com/Strazahq/midpoint-mcp-server/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/Strazahq/midpoint-mcp-server/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/Strazahq/midpoint-mcp-server?label=release"></a>
  <a href="docs/midpoint-versions.md"><img alt="midPoint 4.10 and 4.11" src="https://img.shields.io/badge/midPoint-4.10%20%7C%204.11-blue"></a>
  <a href="LICENSE"><img alt="License: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a>
</p>

<p align="center">
  <a href="https://strazahq.github.io/midpoint-mcp-server/">Try the demo</a> ·
  <a href="#quickstart">Quickstart</a> ·
  <a href="docs/README.md">Docs</a> ·
  <a href="docs/tools.md">Tools</a> ·
  <a href="docs/configuration.md">Configuration</a> ·
  <a href="docs/misconfigurations.md">Security checklist</a> ·
  <a href="CHANGELOG.md">Changelog</a>
</p>

midpoint-mcp-server connects AI assistants to
[Evolveum midPoint](https://evolveum.com/midpoint/) through the
[Model Context Protocol](https://modelcontextprotocol.io) (MCP). People ask for access, decide
approvals and check their team in the chat they already use. Administrators search users, roles,
accounts and the audit trail, and find out what failed last night. It is one static Go binary.

<p align="center">
  <a href="https://strazahq.github.io/midpoint-mcp-server/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/images/approval-inbox-dark.png">
      <img alt="A chat where Dana Lee asks what is waiting for approval. The assistant calls
        list_work_items and shows the request inline: Bob Stone asks for the Database admin role,
        with the risk, the justification, and Approve and Reject buttons."
        src="docs/images/approval-inbox-light.png" width="720">
    </picture>
  </a>
</p>

<p align="center"><em>The approval inbox in the <a href="https://strazahq.github.io/midpoint-mcp-server/">demo</a>,
a simulated chat with sample data that runs in your browser.</em></p>

| You can ask | What happens |
| --- | --- |
| "What's waiting for my approval?" | Shows your approval inbox. You approve or reject with a comment, or claim a request offered to your group. |
| "I need access to the finance reports." | Lists the roles midPoint lets you request, for yourself or someone else, and sends the request. |
| "What can my team access?" | Shows your direct reports, the access each one has and where it came from, and what expires soon. |
| "What failed since yesterday?" | Collects failed tasks, broken accounts, systems that are down and audit errors. |
| "Which accounts have no owner?" | Searches users, roles, orgs, services, accounts and resources with midPoint's query language. |
| "Disable this user." | Changes midPoint, once you turn writes on. Until then you get a preview of the exact request. |

[All 39 tools](docs/tools.md) are listed in the docs. Apps that support
[MCP Apps](https://github.com/modelcontextprotocol/ext-apps) also show four
[interactive views](docs/views.md). Other apps get the same answers as text.

## Quickstart

This runs the server on your own machine with your own midPoint login.

1. Download the archive for Linux, macOS or Windows from the
   [releases page](https://github.com/Strazahq/midpoint-mcp-server/releases) and unpack it.
   [Check a release](docs/install.md#check-a-release) shows how to verify its signature.
2. Add the server to your MCP client. For Claude Desktop, edit `claude_desktop_config.json`:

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

3. Restart the client and ask it to run `whoami`. It answers with your midPoint login and says
   `personal mode`.

The file now holds your password, so keep it private. To let the assistant change midPoint, add
`"MIDPOINT_MCP_ALLOW_WRITES": "true"` to `env`.

[Install and connect](docs/install.md) covers VS Code, Docker, Kubernetes and building from source.

## How it works

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/how-it-works-dark.svg">
    <img alt="An AI app calls midpoint-mcp-server over MCP. The server works out who is calling and
      calls midPoint's REST API as that person. midPoint decides what the person may see and do,
      runs approvals and keeps the audit trail."
      src="docs/images/how-it-works-light.svg" width="760">
  </picture>
</p>

The server has two modes. The mode decides which midPoint user each call runs as.

| | Personal mode | Shared mode |
| --- | --- | --- |
| Who it serves | One person | Many people |
| Where it runs | On your machine, started by your MCP client | On a server, over HTTP |
| Signs in to midPoint with | Your own login | A service account that acts as each caller |
| Needs an identity provider | No | Yes, any OIDC provider, such as Keycloak or Microsoft Entra ID |

### Run it for your organization

Shared mode takes five steps: an audience in your identity provider, a service account in midPoint,
one matching midPoint user per person, the server, and a check.
[Set up shared mode](docs/modes.md#set-up-shared-mode) walks through them. Read the
[misconfigurations that break security](docs/misconfigurations.md) before you start the server,
because some of them let one person act as another.

## Security

- **midPoint decides.** The server grants nothing itself. midPoint applies the person's
  authorizations and approval policies to every call, and its audit trail names that person.
- **Writes are off by default.** Each write tool returns a preview until you set
  `MIDPOINT_MCP_ALLOW_WRITES=true`. Write tools take the names of the user and role they change, so
  the app that asks you to allow a call shows names you can check.
- **Credentials come from the environment only.** The server never writes them to disk, logs or tool
  output.
- **In shared mode, protect the service account.** Whoever holds its password can act as every person
  it may act for. Keep that group small. [Authorization](docs/authorization.md) lists each grant
  and why it is needed.
- **Text from midPoint can mislead a model.** Descriptions and comments are written by other people.
  They reach the assistant marked as untrusted, but keep confirming each write yourself.
- **Hiding something in midPoint's pages does not hide it here.** The server shows whatever the
  person may read through midPoint's REST API.

[Limits and risks](docs/limits.md) has the full list.

## Documentation

| Page | What it covers |
| --- | --- |
| [Install and connect](docs/install.md) | Binary, release signatures, Claude Desktop, VS Code, Docker, Kubernetes, HTTP |
| [Personal and shared mode](docs/modes.md) | Choosing a mode, setting up shared mode, how a caller is identified |
| [Configuration](docs/configuration.md) | Every setting, the settings file, request fields |
| [Tools](docs/tools.md) and [views](docs/views.md) | What each tool does and which ones change midPoint |
| [Identity providers](docs/identity-providers.md) | Keycloak, Microsoft Entra ID and others, agent tokens |
| [Authorization](docs/authorization.md) | The midPoint rights each tool needs |
| [Misconfigurations](docs/misconfigurations.md) | Mistakes that break security and how to spot them |
| [Limits and risks](docs/limits.md) | What the server can't do and what to watch for |
| [Build, test and release](docs/development.md) | Tests, CI, version numbers |

## midPoint versions

The server supports midPoint 4.10 and 4.11. Other versions are not tested.
[midPoint versions](docs/midpoint-versions.md) says what was checked on each one.

## License

Apache-2.0. See [LICENSE](LICENSE).
