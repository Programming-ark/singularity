# CLI reference

Every command starts with singularity. Run commands at the workspace root unless a guide says otherwise. Replace uppercase placeholders with your own values.

## Setup and navigation

| Command | Purpose |
| --- | --- |
| `singularity --help` | List commands in your installed build. |
| `singularity init [--advanced]` | [Initialize a new workspace](/docs/quickstart/). |
| `singularity analyze [--create DIRECTORY]` | [Inspect a Git project](/docs/existing-projects/) and optionally create a separate workspace. |
| `singularity shell` | Print instructions for [prompt integration](/docs/shell/). |
| `singularity shell bash` | Emit the Bash hook. Use `powershell` for its PowerShell equivalent. |
| `singularity shell prompt` | Render the local context and outstanding handoff counts. |
| `singularity switch CONTEXT` | Switch to a branch name or reflection ID. Alias for `checkout`. |

## Daily commands

| Command | Purpose |
| --- | --- |
| `singularity start NAME --domain DOMAIN` | Create and enter a reflection. Add `--description "summary"` if needed. |
| `singularity status` | Context, parent, handoffs, workspace paths and a suggested action. |
| `singularity check` | Flag uncommitted paths with no unique owner or requiring another domain. |
| `singularity config` | Display the effective [Git author](/docs/installation/#before-your-first-commit). |
| `singularity config --name NAME --email EMAIL` | Set both author fields in the current workspace. |
| `singularity config user.name [VALUE]` | Read or change one field. Use `user.email` for the email address. |
| `singularity commit -m "message"` | Capture all eligible changes in the active reflection. |
| `singularity diff` | Compare the workspace with the parent. |
| `singularity finish` | Consolidate committed changes. Accepts `--handoff-mode wait` or `--handoff-mode split`. |
| `singularity inbox [--json]` | Incoming and outgoing requests for this context. |
| `singularity dashboard [--json]` | Project totals by domain. |

## Reflection commands

Prefix these commands with `singularity reflection`. Put options before positional names and IDs.

| Subcommand | Options and arguments |
| --- | --- |
| `create` | `--name NAME --description TEXT` with optional `--domain DOMAIN`, `--priority LEVEL` and repeatable `--scope TAG` |
| `list` | Filter by `--domain`, `--scope`, `--status` or `--search` |
| `show` | `[--lineage] [--snapshot] [--handoffs] NAME_OR_ID` |
| `context` | Display the active reflection, or supply a name or ID to enter it |
| `consolidate` | `--handoff-mode wait` by default, or `--handoff-mode split` |
| `archive` | `[--reason TEXT] [--force] NAME_OR_ID` |
| `delete` | `--force --reason TEXT NAME_OR_ID` permanently deletes the reflection |

Both `list` and `show` accept `--output table`, `--output json` or `--output yaml`. See [Reflections](/docs/reflections/) for lineage and deletion rules.

## Workspace commands

| Command | Purpose |
| --- | --- |
| `singularity workspace status` | List uncommitted paths. |
| `singularity workspace diff --parent` | Compare files with the reflection parent. |
| `singularity workspace reset --tracked` | Preview restoring tracked paths from the active commit. |
| `singularity workspace reset --untracked` | Preview resetting untracked paths against the parent. |
| `singularity history` | List numbered recovery points. |
| `singularity workspace restore` | Preview the last snapshot. Alias for `singularity undo`. |
| `singularity undo --snapshot N` | Preview numbered snapshot N. |

Reset and restore require an active reflection. Add `--apply` only after checking the [recovery preview](/docs/recovery/).

## Handoff commands

Prefix each entry with `singularity handoff`. List and show support the same output formats as reflection commands.

| Subcommand | Purpose |
| --- | --- |
| `list` | Filter by `--source DOMAIN`, `--target DOMAIN` and `--status STATE`. |
| `show ID` | Inspect paths, commit range, decision context and history. |
| `diff ID` | Display the full proposed range. |
| `reason ID "text"` | Set or revise the proposal’s rationale. |
| `review ID` | Add notes interactively or use `--reviewer NAME --notes TEXT`. |
| `approve ID --reason TEXT` | Approve in the designated context. |
| `reject ID --reason TEXT` | Reject in the designated context. |
| `cancel ID` | Withdraw a pending or approved request. |
| `archive ID` | Retain a rejected, cancelled or completed record as archived. |
| `remote` | List published handoff IDs. |
| `publish ID` | Publish a pending proposal or sign and send a decision. |
| `receive ID` | Import a proposal or verify and accept a signed response. |

## Remote and source commands

| Command | Purpose |
| --- | --- |
| `singularity remote set-origin URL` | Set the managed repository origin. |
| `singularity remote show` | Show origin and configuration branch. |
| `singularity remote clone URL [DIRECTORY]` | Clone source and shared configuration. Omit both arguments to use the current workspace origin. |
| `singularity push` | Replace the [shared configuration snapshot](/docs/remotes/). |
| `singularity source push DOMAIN` | Publish a domain branch for a pull request. |
| `singularity source pull CONTEXT` | Fast-forward an inactive domain or root from its matching branch. |
| `singularity source update DOMAIN` | Fast-forward an inactive domain from the remote root. |
