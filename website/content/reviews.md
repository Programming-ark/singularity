# Reviewing changes

Review notes explain what you found. An approval or rejection records the decision that controls consolidation.

## Read the proposal

Choose an ID from `singularity inbox` or `singularity handoff list`. Check its source, target paths, commit range and resolution context.

```bash
singularity handoff show HANDOFF_ID
singularity handoff diff HANDOFF_ID
```

Check the full diff for dependencies outside your domain. If the request came from another workspace, confirm the source and intended change with its author before signing a decision.

## Leave review notes

Review notes can be recorded from any context. Run the interactive command or supply both flags for a scripted note.

```bash
singularity handoff review HANDOFF_ID --reviewer "Sam" --notes "Checked the month boundary"
```

Notes are optional. The reviewer name entered here is descriptive. A decision separately records the local OS account, context commit and policy revision.

## Approve or reject

Switch to the exact resolution context shown by `handoff show`. A child reflection of that branch cannot decide on its behalf. For a request resolved by `finance`, approve with a nonempty reason.

```bash
singularity switch finance
singularity handoff approve HANDOFF_ID --reason "Reporting interval verified"
```

Alternatively, reject the pending request and state the change needed.

```bash
singularity handoff reject HANDOFF_ID --reason "Exclude test accounts from totals"
```

On separate machines, [publish the signed decision](/docs/signed-reviews/#send-the-decision). In the same workspace, switch back to the source reflection and run `singularity finish` after all approvals. A policy change requires approval to be confirmed again under the current revision.

## Close old requests

Cancel a pending or approved request when it has been superseded. Archive a cancelled, rejected or completed record to retain its history.

```bash
singularity handoff cancel HANDOFF_ID --reason "Replaced by the revised report"
singularity handoff archive HANDOFF_ID
```

These operations update the local registry. Coordinate with the other workspace separately if a proposal was published.
