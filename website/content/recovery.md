# Workspace recovery

Preview the files a reset would touch. Recover from the latest checkout snapshot or choose an older recovery point without moving a branch tip.

## Inspect before resetting

Run the following in an active reflection. A workspace status shows uncommitted changes. The parent diff also includes work already committed on the reflection.

```bash
singularity workspace status
singularity workspace diff --parent
```

If you have work you cannot afford to lose, keep an independent copy before applying any reset or restore.

## Choose the reset mode

| Mode | Effect when applied |
| --- | --- |
| `--tracked` | Restore tracked modifications and deletions from the active reflection’s last commit. Leave new files alone. |
| `--untracked` | For each current untracked path, restore the parent’s version if one exists or remove that path if absent from the parent. Leave tracked edits alone. |

Choose exactly one mode. Neither preview below writes changes to your files.

```bash
singularity workspace reset --tracked
singularity workspace reset --untracked
```

To apply only the tracked reset after checking the preview, run the command below. Singularity saves a recovery snapshot first. Conflicting files or directories can block the operation.

```bash
singularity workspace reset --tracked --apply
```

## Restore the last snapshot

Preview the paths that would change. The shortcut `singularity undo` is equivalent to `singularity workspace restore`.

```bash
singularity undo
```

When the preview is correct, apply the restore. This replaces the current uncommitted state, so preserve any newer edits first.

```bash
singularity undo --apply
singularity workspace status
```

## Choose a recovery point

The automatic checkout slot changes as you switch contexts. A separate history keeps the five most recent distinct dirty snapshots per context. In an active reflection, list the points and preview a number marked available.

```bash
singularity history
singularity undo --snapshot 2
```

Number 1 is the newest entry. Numbers can move after another save. Check the list again before using `singularity undo --snapshot 2 --apply`.

> A snapshot marked **older base** belongs to a different committed tree. Restoration is blocked to protect newer work. The snapshot remains stored. Undo does not reverse a commit, a consolidation or a remote push.
