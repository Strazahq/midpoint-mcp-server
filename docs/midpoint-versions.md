# midPoint versions

The server supports **midPoint 4.10 and 4.11**.

| midPoint | Status | What was checked |
| --- | --- | --- |
| 4.11.0 | Supported | On 2026-12-27, a copy of a 4.10.5 deployment was upgraded to 4.11.0. All 39 tools were called, as an administrator, as a person who requests a role and as a manager who approves it. The answers had the same fields as on 4.10.5. The live tests in this repository passed, including the one that compares the request preview with what midPoint then allows. In shared mode, a person signed in through Keycloak and ran read-only tools. |
| 4.10 | Supported | The `[live]` notes in these docs were made on 4.10.3. The tool calls and live tests above also passed on 4.10.5. |
| 4.8, 4.9 | Not tested | They may not work, even partly. See below. |

Not yet checked on 4.11: writes in shared mode, and tokens that an agent gets for itself.

midPoint 4.8 and 4.9 have older layouts of what the server reads. Value metadata (`@metadata`) on
assignments, role memberships and cases holds where an assignment came from and which role grants
another. The server falls back to the older `metadata` container for creation times and assignment
origin, but "comes with …" needs the 4.10 layout. Approval cases (stages, approvers, work items
offered to a group), the query language the searches use, the REST actions it relies on
(`Switch-To-Principal` with archetype-scoped `#proxy`, claim, release, cancel, task and resource
actions) and the audit script route may also differ. Check the same areas first on a version newer
than 4.11.

Before you run another version, run `go test ./...`, then the live checks in
[authorization.md](authorization.md#verify-a-deployment) against a test midPoint of that version.
Report what differs in an issue.
