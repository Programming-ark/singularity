# Reflection commands

Run these commands from the workspace root after `singularity init`.

A **domain** owns repository paths, such as `users/**`. A **reflection** tracks
a specific piece of work within that domain. For example, a `jwt` reflection
can be a child of `sign-in`, which is itself a child of `users`. Consolidation
follows the immediate parent at each step. You can check out either a domain
branch or a reflection.

For a handoff sent to `finance`, the default decision context is the
`finance` domain branch. Use `singularity handoff show <id>` to check the
recorded context if policy delegates the decision elsewhere.

## Create and select a reflection

```bash
singularity reflection create --name auth --domain users --description "Implement user authentication"
singularity reflection context auth
singularity reflection context
```

Use `--domain` when creating a reflection from the repository root. Creating
from a reflection uses that reflection as the parent. You can set a priority
with `--priority low|normal|high|critical`. The current CLI accepts repeatable
`--scope` values as descriptive tags.

Run `context` with a name or ID to select the active reflection, or without an
argument to display it. Selecting a reflection switches the workspace and
saves and restores snapshots just like `singularity checkout <context>`.
Files carry across contexts while the destination keeps its own tracked
contents, saved edits, and saved deletions.
The selection persists in the managed Git repository and applies to subsequent
commands. Use `reflection show --snapshot <name-or-id>` to check whether a
saved workspace is available. The [workspace guide](workspace-commands.md) covers status, reset, and recovery without switching contexts.

## Discover and inspect

```bash
singularity reflection list --domain users --status active
singularity reflection list --search authentication --output json
singularity reflection show --lineage --handoffs auth
```

`list` can filter by domain, descriptive tag (`--scope`), status, and search
text. Both `list` and `show` support `--output table|json|yaml`. `show` accepts
a name or ID. `--lineage` displays ancestors and direct children.

## Consolidate and route cross-domain work

```bash
singularity reflection context auth
singularity commit -m "Implement authentication"
singularity reflection consolidate --handoff-mode wait
# Or apply in-domain changes immediately
singularity reflection consolidate --handoff-mode split
```

Commit captures tracked edits and deletions plus non-ignored new files from
the visible workspace into the active reflection's Git history. It uses your
Git author configuration. On the first interactive commit, missing name or
email values are requested and saved locally. Inspect them with
`singularity config`. For scripts, set both in advance with
`singularity config --name "Your Name" --email "you@example.com"`.
Checkout snapshots remain separate Git tree refs
for recovering uncommitted work.

Consolidation applies committed work to the active reflection's recorded
parent. It validates linear source history and resolves ownership of changed paths.

Under the **Handoff** strategy, consolidation groups changes owned by other
domains and registers one pending handoff per destination domain. Retrying
the same commit range reuses those records. Use `show --handoffs` to inspect
them and see the [handoff command guide](handoff-commands.md) for review commands.

- **Wait** holds the entire batch. Rerun consolidation after every handoff
  for the range is approved to apply it. A rejection leaves the parent
  unchanged.
- **Split** records in-domain changes in a parent commit immediately.
  Rerun consolidation after every handoff for the range is approved to apply
  the remaining changes. A rejection leaves those changes out while retaining
  what was already applied. Retrying the same split creates no duplicate
  parent commit. If the parent advances independently after a split,
  Singularity stops instead of overwriting its newer history.

The **Reject Merge** strategy rejects cross-domain changes without creating
handoffs. A path with no owner or multiple owners blocks consolidation.

## Archive and delete

```bash
singularity reflection archive --reason "Consolidated" auth
singularity reflection delete --force --reason "Created in error" old-reflection
```

Archive preserves lineage and the managed branch. Pending handoffs prevent
normal archiving. Use `--force` to override that archive check. Permanent
deletion requires a reason and refuses to delete the active reflection,
a parent of another reflection, or a reflection with pending handoffs.
