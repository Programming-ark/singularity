# Workspaces

The files you edit belong to the active context. Learn which changes follow you when you switch and which changes become part of a commit.

## Inspect the workspace

Run commands from the directory containing `.singularity/`. The managed repository stores Git history, while the workspace root is where you edit project files.

```bash
singularity status
singularity workspace status
singularity diff
```

| Command | What it compares |
| --- | --- |
| `status` | Current context, inbox, ownership and uncommitted changes |
| `workspace status` | Visible files against the active commit |
| `diff` or `workspace diff --parent` | Current files against the parent, including committed work and local edits |

A clean workspace can still have a diff against its parent. That means your reflection contains commits the parent does not yet have.

## Switch contexts

Try this after the [quickstart](/docs/quickstart/). Leave an unfinished edit, visit another context, then return.

```bash
printf 'Add a retry option\n' >> users/sign-in.txt
singularity switch finance
singularity workspace status
singularity switch sign-in
singularity workspace status
```

The outgoing context saves tracked edits, deletions and non-ignored new files. The destination keeps its own tracked contents and saved edits, including saved deletions. Other nonconflicting files can carry across. Always inspect status before committing in the destination.

> Switching contexts shares a working directory. Use separate clones for parallel editors or coding agents. Ownership checks apply at consolidation and do not restrict filesystem access.

## Record changes

A commit requires an active reflection and a Git author. Review the files before committing. Singularity captures the full set of visible changes without a separate staging step.

```bash
singularity check
singularity commit -m "Document a retry option"
singularity diff
```

Non-ignored new files are included. Keep credentials out of the workspace. The managed metadata directories are excluded. A commit advances only the active reflection. Run [consolidation](/docs/consolidation/) when the work is ready.

## Recover unfinished work

A checkout snapshot is separate from Git commit history. To inspect one before switching, run `singularity reflection show --snapshot sign-in`. For resets and numbered recovery points, follow [Workspace recovery](/docs/recovery/).
