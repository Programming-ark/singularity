# Inbox and dashboard

Use the inbox to find your next review. Use the dashboard to see where requests are gathering across the project.

## Open the inbox

```bash
singularity inbox
```

**Review here** lists pending requests for the current resolution context. **Requested here** lists pending, approved and rejected handoffs originating from this exact reflection. A sibling reflection in the same domain has its own outgoing list.

Switch to the context where you expect to act, then inspect a request by ID.

```bash
singularity switch finance
singularity inbox
singularity handoff show HANDOFF_ID
```

If another developer published a request remotely, [receive it](/docs/signed-reviews/#receive-and-inspect) first.

## Compare domains

```bash
singularity dashboard
```

Active tasks count active reflections. Incoming pending requests are grouped by target domain, even if another context has been delegated authority to decide. Outgoing, approved, rejected and completed counts are grouped by source domain. Archived records drop out of these totals.

A domain can therefore show two incoming requests on the dashboard and zero in its prompt. Check each request’s resolution context.

## Automate inspection

The inbox and dashboard can discover a workspace from a subdirectory. Their JSON output is suitable for local scripts. Run the handoff list command at the workspace root for a filtered registry export.

```bash
singularity inbox --json
singularity dashboard --json
singularity handoff list --status pending --output json
```

For VS Code, merge the [example tasks](https://github.com/Programming-ark/singularity/blob/main/shell/tasks.json) into `.vscode/tasks.json`. Open the workspace root, make the CLI available on the editor’s PATH, and choose **Tasks → Run Task** to open the inbox or check paths.
