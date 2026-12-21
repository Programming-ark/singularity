# Consolidation

Consolidation applies a reflection’s committed work to its immediate parent. Choose whether the parent should receive a complete change or the part you already own.

## Check the range

From the source reflection, inspect the parent, the files that differ and any uncommitted edits. Save the changes that belong in the review first.

```bash
singularity reflection context
singularity status
singularity diff
```

Standard consolidation requires linear history that can fast-forward from the parent. Singularity checks the paths changed across the commits. If there is no cross-domain work, `singularity finish` advances the parent immediately.

## Compare the modes

Suppose `sign-in` contains edits to two files and `finance` must approve one of them. Change the mode and review outcome below to see what the `users` parent contains after the next consolidation attempt.

## Wait for every approval

Use the default when the changes depend on each other. For example, a report may need a new field that only exists in the sign-in change.

```bash
singularity finish --handoff-mode wait
```

All changes stay on the reflection while any required approval is missing. A rejection leaves the parent unchanged. A blocked command can still have created handoffs. Look in `singularity inbox` before retrying.

## Apply owned work first

Use split mode when the change to `users` can stand alone, even if the report is rejected.

```bash
singularity finish --handoff-mode split
```

Singularity can put the owned paths into a parent commit immediately. The other paths remain on hold. A rejection keeps the already applied work in place. A partial result can have a successful exit code, so read the status and handoff summary.

## Resume after review

Switch back to the original reflection and repeat the same command after every required [review](/docs/reviews/). An unchanged range reuses its requests. Repeating a split does not duplicate the initial parent commit.

If the parent advances independently after a split, the CLI stops. Preserve both histories and investigate the difference before starting a fresh reflection. Consolidation never publishes to a remote.
