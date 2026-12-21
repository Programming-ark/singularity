# Singularity shell

The shell integrates into your existing terminal. It refreshes after each
command, reads local metadata from the nearest workspace, and leaves your
original prompt in place outside Singularity. It never fetches from Git.

With the updated singularity binary on PATH, run one of these commands.
Add the same line to ~/.bashrc or $PROFILE to enable it for future sessions.

```bash
source <(singularity shell bash)
```

```powershell
singularity shell powershell | Out-String | Invoke-Expression
```

The scripts are embedded in the binary. You can also source prompt.bash or
dot-source prompt.ps1 from this directory. For another shell, use
`singularity shell prompt` as a plain-text segment.

```text
alex@laptop Singularity ~/projects/singularity (users/sign-in out:2)
$
alex@laptop Singularity ~/projects/singularity (finance in:1)
$
```

| Display | Meaning |
| --- | --- |
| users/sign-in | Active domain and task. Root and domain contexts show just their own name. |
| in:1 | One pending decision assigned to this exact context, including delegated reviews. |
| out:2 | Two pending requests from this reflection. |
| rejected:1 | One rejected request to inspect or archive. |
| approved:1 | One approved request. Run `singularity finish` once all requests for the range are approved. |

Zero counts and closed items are hidden. Use `singularity inbox` from any
workspace subdirectory. Use the following shortcuts at the workspace root.

| Command | Effect |
| --- | --- |
| `singularity start login --domain users` | Create and enter a task from the root. From a task the active parent is inherited. |
| `singularity switch finance` | Switch contexts, preserving workspace edits. |
| `singularity status` | Inspect work, ownership, inbox, and a suggested next action. |
| `singularity check` | Exit nonzero if uncommitted paths need ownership review. |
| `singularity diff` | Compare against the parent, including workspace edits. |
| `singularity finish` | Consolidate committed changes and request required handoffs. |
| `singularity undo` | Preview restoration of the current snapshot. |
| `singularity history` | List recovery points for this reflection. |

## Editors and automation

The [VS Code tasks](tasks.json) run status, check, inbox, and dashboard with the
workspace root as the working directory. Merge the tasks into .vscode/tasks.json
in your workspace and use **Tasks → Run Task**. The CLI must be on the editor's PATH.

Use `singularity dashboard --json` to summarize all local domains or
`singularity inbox --json` to inspect one context. The dashboard groups incoming
requests by target domain. The prompt groups them by the context that can decide.

For parallel coding agents use a separate workspace per worker. Clone a
configured project for each worker, start a reflection, and have the worker run
`singularity check` before committing. Review the diff before finishing.
Ownership checks do not restrict filesystem access or isolate a process.

See the [handoff guide](../docs/handoff-commands.md) to exchange requests
across workspaces.