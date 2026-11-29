# Handoff commands

Run these commands from the initialized workspace root. Consolidation can
create handoffs automatically under the **Handoff** policy. To request one
explicitly, select the source reflection and name the destination domain.

```bash
singularity reflection context auth
singularity handoff create --reason "Finance review" finance
singularity handoff list --target finance --status pending
singularity handoff show <id>
```

Creation requires committed changes owned by the target domain. Repeating a
request for the same source commit range and destination returns the existing
handoff. Both `list` and `show` support `--output table|json|yaml`. List also
accepts `--source` to filter by source domain.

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
