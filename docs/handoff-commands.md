# Handoff commands

Run these commands from the initialized workspace root. Under the **Handoff**
policy, consolidation proposes a pending handoff for each destination domain
that owns part of the reflection's committed work.

```bash
singularity reflection context auth
singularity reflection consolidate
singularity handoff list --target finance --status pending
singularity handoff reason <id> "Finance review"
singularity handoff show <id>
```

Use `reason` to attach or revise the explanation on an existing handoff.
Consolidation controls the source, target, commits, and affected paths.
Repeating consolidation for the same commit range and destination reuses
the existing handoff. Both `list` and `show` support
`--output table|json|yaml`. List also accepts `--source` to filter by source
domain.
## Review and close

```bash
singularity handoff approve --reason "Reviewed by finance" <id>
singularity handoff reject --reason "Outside the agreed work" <id>
singularity handoff cancel --reason "Superseded" <id>
singularity handoff archive <id>
```

Approve or reject a pending handoff. Cancel a pending or approved handoff.
Archive a rejected, cancelled, or completed handoff. Changes in status and
their reasons are retained in the handoff history. Approval records a
decision in the local registry. Applying approved work and checking reviewer
identity are planned.
