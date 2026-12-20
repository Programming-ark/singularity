# Workspace commands

Run these commands from an initialized workspace root. Check out an active
reflection before comparing with its parent, resetting files, or restoring a
snapshot.

| Command | Effect |
| --- | --- |
| `singularity workspace status` | Show modified and deleted tracked files and non-ignored untracked files relative to the active context's commit. |
| `singularity workspace diff --parent` | Print a Git patch comparing the visible workspace with the parent logical branch's current commit. |
| `singularity workspace reset --untracked` | Preview resetting the current untracked files against the parent. |
| `singularity workspace reset --tracked` | Preview restoring tracked paths from the active reflection's commit. |
| `singularity workspace restore` | Preview restoring the active reflection's saved workspace. |

## Reset and recover

An untracked reset considers the untracked files currently in your workspace.
It restores the parent's committed version where the parent has the same
path, and removes the file where the parent has no version. It leaves tracked
edits and deletions in place. It does not import other files from the parent.

A tracked reset restores modifications and deletions to the reflection's own
last commit. Untracked files stay in place. An overlapping file or directory
that would need to be overwritten blocks the reset.

```bash
singularity workspace status
singularity workspace diff --parent
singularity workspace reset --untracked
singularity workspace reset --untracked --apply
```

A reset writes a recovery snapshot before it changes any files. There is one
saved workspace per reflection, so the reset replaces that reflection's
previous snapshot. To recover immediately:

```bash
singularity workspace restore
singularity workspace restore --apply
```

Review the preview before restoring. Restoration replaces the current
uncommitted state with the saved state and keeps the snapshot available.
Singularity refuses restoration if the reflection's committed tree has changed
since the snapshot was saved. An ordinary checkout away from the reflection
can replace its saved snapshot.

Use `singularity history` to list the last five distinct dirty snapshots
for this reflection. The newest entry is 1. To preview an older entry, run
`singularity undo --snapshot 2`. Review the paths before repeating the command
with `--apply`. An entry marked “older base” cannot be applied. Restoration
replaces current edits, so save any work you want to keep first.

Both reset modes and recovery preserve ignored untracked files and repository
internals. These commands leave the active context and all branch tips intact.

The [workspace reset playground](../playground/README.md#3-inspect-reset-and-recover-a-workspace)
walks through a carried file, a tracked deletion, and a reset that would
overwrite an untracked directory.
