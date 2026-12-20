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

You can list, inspect, and add review notes from any logical context. Check
`handoff show <id>` for the **resolution context**, then switch to that exact
logical branch to approve or reject. Its child reflections have their own
contexts.

```bash
singularity handoff review <id>
singularity checkout finance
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
for wait and split modes.

The resolution context defaults to the destination domain branch. A domain can
delegate decisions to another managed logical branch using the following
field in `.singularity/policy.yaml`:

```yaml
domains:
  finance:
    paths: [finance/**]
    handoff_resolution_context: main
```

New proposals record that context when they are created. Older handoffs
default to their destination domain. Older approvals that lack decision
provenance need to be confirmed again in the resolution context before
consolidation. New decisions record the local OS account, context commit, and
policy file fingerprint. A domain can restrict local decisions with a `reviewers` list of exact OS
account names. An omitted or empty list allows any local account in the
resolution context. Local policy and registry files are editable by the workspace
owner. After a policy change, confirm approval again before consolidating.
Successful consolidation marks applied handoffs Completed.

## Exchange reviews with another workspace

Both workspaces need the same policy bytes and a common origin. Use a Git
signing key configured for the reviewer's managed repository and configure
Git verification on the requester. For SSH signing, configure
`gpg.format=ssh`, the reviewer's `user.signingkey` and the requester's
`gpg.ssh.allowedSignersFile`. Set the target domain's `reviewer_keys` list
to permitted fingerprints as printed by Git's `%GF`. A remote decision must
have Git signature status G and match this list. Keep trust configuration
under your control.

1. The requester runs `singularity finish` and `singularity handoff publish <id>`.
   This shares the entire source commit history, including other domains, and
   review metadata on `singularity/handoffs/<id>`. Only publish to an appropriate
   repository. Proposals themselves are unsigned.
2. The reviewer runs `singularity handoff remote` to list published IDs, then
   `singularity handoff receive <id>`. Inspect `singularity handoff show <id>`
   and `singularity handoff diff <id>` for the full proposed range.
3. Switch to the resolution context, approve or reject with a reason, then run
   `singularity handoff publish <id>` to sign and publish the decision.
4. The requester runs `singularity handoff receive <id>` and checks
   `singularity inbox`. After all approvals, run `singularity finish` in the
   source reflection.

Exchange is manual. Published branches remain on the remote. Cancellation,
archival and completion stay local. Protect remote branches against forced
updates and restrict write access.
