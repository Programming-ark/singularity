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
singularity handoff review <id>
singularity handoff approve <id> --reason "Ownership validation passed"
singularity handoff reject <id> --reason "Outside the agreed work"
singularity handoff cancel --reason "Superseded" <id>
singularity handoff archive <id>
```

Reviews are optional and recommended. `review` prompts for a reviewer name
and notes, or accepts `--reviewer` and `--notes` for scripted use. Each review
adds analysis without changing the handoff's status.

Approve or reject a pending handoff with a non-empty reason. The decision
and rationale are recorded separately from the initial handoff reason and
the review notes. Cancel a pending or approved handoff.
Archive a rejected, cancelled, or completed handoff. Changes in status and
their reasons are retained in the handoff history. Approval records a decision
in the local registry. Once every required handoff is approved, rerun
consolidation from the source reflection to apply the held changes. See the
[reflection guide](reflection-commands.md#consolidate-and-route-cross-domain-work)
for wait and split modes. Reviewer identity verification is planned.
