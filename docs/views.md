# Interactive views

Hosts that render [MCP Apps](https://github.com/modelcontextprotocol/ext-apps)
views get four interactive screens, embedded in the binary.
[docs/ui-contract.md](ui-contract.md) specifies them.

| View | Resource | Opened by |
| --- | --- | --- |
| Approval inbox: open work items assigned to you, with context, to approve or reject | `ui://midpoint/approval-inbox` | `list_work_items`, `decide_work_item` |
| Get access: the roles your midPoint request rules let you request, for you or someone you may request for, with a request button | `ui://midpoint/request-access` | `list_requestable_roles`, `request_role`, `list_request_targets` |
| My requests: the approval cases you started, where each stands, and withdrawing one | `ui://midpoint/my-requests` | `list_my_requests`, `get_case`, `cancel_request` |
| My team's access: your team and each person's access, and removing a direct report's role | `ui://midpoint/access-review` | `list_my_team`, `get_user_assignments`, `unassign_role` |

A session counts as a UI session when its client advertises the
`io.modelcontextprotocol/ui` extension with the `text/html;profile=mcp-app` MIME
type. Only a UI session sees `_meta.ui` on tools and the `ui://midpoint/*` resources
in `resources/list`. In a UI session, tools that no view uses are marked as visible
to the model only. Any other session's tool list is unchanged. A view document can
be read in any session.

The results of the twelve tools that views render or call carry three fields in
every session: `tool`, `acting`, which is the identity midPoint ran the call as, and
`server`, which reports the write gate, features and versions. They are the ten
tools in the table above, plus `list_my_managers` and `whoami`.
