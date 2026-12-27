# Tools

Every tool runs as the identity described in [Choose how to run it](modes.md),
so midPoint only returns and changes what that identity may see and change. Tools
marked "Write gate" return a dry-run preview of the exact request until
`MIDPOINT_MCP_ALLOW_WRITES=true`. The other tools only read. List tools return 20
results by default and at most 100.

## Identity

| Tool | What it does |
| --- | --- |
| `ping` | Checks the connection and reports the identity midPoint authenticated. |
| `whoami` | Reports the identity midPoint acts as, the mode (`personal` or `resource-server`), whether the call is impersonated, and that identity's org links. Call it first when a `list_my_*` tool comes back empty unexpectedly. |

## Users, roles and resources

| Tool | What it does |
| --- | --- |
| `search_users` | Finds users by a substring of name, full name or email, or by exact oid. |
| `get_user` | Reads one user by oid. |
| `get_user_assignments` | Lists a user's direct assignments and effective role membership, each marked direct or inherited, and where each assignment came from: who created, requested and approved it. |
| `get_my_access` | The same for the caller's own access. |
| `list_roles`, `get_role` | Lists roles, or reads one role by oid. |
| `list_resources`, `get_resource` | Lists connected systems, or reads one by oid with its connection status where midPoint reports it. |

## Requests and approvals

| Tool | What it does |
| --- | --- |
| `list_requestable_roles` | Lists the roles the caller may request, for themselves or with `forUser` for someone else: from midPoint's request rules for the caller, each with its relations, fields, dates and the rules that allow it; or, without the rules, the roles flagged `requestable`. Roles the person already holds are left out. `query` filters by name or display name, up to 100 characters. |
| `list_request_targets` | Lists whom the caller may request for, according to their midPoint request rules, each with the rules that allow it. |
| `request_role` | Requests a role for the caller or someone else, with optional `relation`, `validFrom`, `validTo` and form `fields`. It refuses a role or relation the caller's midPoint request rules don't offer (a relation other than member only where a rule names it); without the rules, roles not flagged `requestable`. The result says `GRANTED` only when midPoint shows the role on the person after the request. It says that the request waits, that midPoint rejected it at once, or that the result is not known yet. Write gate. |
| `list_my_requests` | Lists the approval cases the caller started. |
| `cancel_request` | Withdraws the caller's own open request, after checking its requester and state. midPoint must allow the caller to cancel the case. Write gate. |
| `list_work_items` | Lists the caller's approval inbox, including requests offered to a group the caller belongs to (`offered`, `offeredTo`). |
| `claim_work_item`, `release_work_item` | Claims a request offered to the caller's group, so only the caller can decide it, or hands it back. midPoint needs the approver to be able to read offered items, see [authorization.md](authorization.md). Write gate. |
| `get_case` | Reads an approval case with its work items. |
| `decide_work_item` | Approves or rejects a work item in the caller's inbox, with an optional comment, and reports the outcome midPoint recorded. It refuses an item that is not open or not the caller's, even with writes off. Write gate. |

## Managers and teams

| Tool | What it does |
| --- | --- |
| `list_my_team` | Lists the caller's direct reports: the members of the orgs the caller manages. |
| `list_my_managers` | Lists the managers of the orgs the caller belongs to. |
| `list_my_teammates` | Lists the other members of the orgs the caller belongs to. |
| `list_expiring_access` | Lists the assignments of the caller and their direct reports that end within the next days (30 by default), soonest first. |

Team results name the identity they answered for and the org links they used, so an
empty result shows why it is empty. The `team.*` keys of the settings file decide
which org links count. A manager who is not a superuser sees reports only with a
read authorization over them, because being an org manager does not grant it.
midPoint's usual answer is an authorization whose object selector uses
`orgRelation` with `subjectRelation` set to the manager relation.

## Reports

| Tool | What it does |
| --- | --- |
| `search_objects` | Searches users, roles, orgs, services, shadows or resources with a midPoint query-language filter, for ad hoc reports such as orphaned accounts. |
| `search_audit` | Queries the audit trail over a time range, the last 30 days by default, by initiator, target, event type, outcome or channel. midPoint 4.10 has no REST audit endpoint, so this runs a server-side script. It needs script-execution authorization and does not work in shared mode. |
| `list_recent_errors` | What failed in the last hours (default 24, at most 168). It checks failed tasks, accounts with failed operations, dead accounts and accounts with pending operations, systems that aren't up, and audit errors. Each source answers on its own, and the audit part is skipped without script access. |

## Administration

Every write tool takes the midPoint `name` of the user and role it changes
(`userName`, `roleName`) next to their OIDs, so an app that asks you to
allow the call shows names you can check. The server refuses a name that
doesn't match its OID before writing.

| Tool | What it does |
| --- | --- |
| `create_user` | Creates a user. Write gate. |
| `enable_user`, `disable_user` | Enables or disables a user. Write gate. |
| `assign_role`, `unassign_role` | Adds or removes a user's role assignment. Use `assign_role` for a deliberate grant. Write gate. |
| `recompute_user` | Makes midPoint recompute a user, so it applies its policies again and propagates the changes. Write gate. |

## Tasks and systems

| Tool | What it does |
| --- | --- |
| `list_tasks` | Lists the server tasks the caller may see, by name, execution state, result status or finish time (`finishedSince`, e.g. `24h`). |
| `get_task` | Reads one task: its state, result message, item counts by outcome and the last failed item. |
| `run_task`, `suspend_task`, `resume_task` | Runs, suspends or resumes a task named by `taskOid` and `taskName`. They refuse a run or resume that midPoint would ignore or reject for the task's state, and report the state read back afterwards. Write gate. |
| `test_resource` | Tests a system's connection (`resourceOid`, `resourceName`) and reports the failed checks. Write gate, because midPoint contacts the system and stores the outcome. |
