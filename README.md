# Singularity

**Ownership-aware governance built on top of Git.**

Singularity governs how work moves through a repository.

Git answers:

```text
What changed?
```

Singularity answers:

```text
Who owns it?
Where does it belong?
How did it get here?
How is it allowed to evolve?
```

Instead of relying on branch naming conventions, code reviews, and team agreements to enforce repository boundaries, Singularity introduces ownership domains, lineage tracking, reflections, and governed handoffs.

Git remains the source of truth for history.

Singularity becomes the source of truth for ownership and governance.

---

# Why Singularity Exists

Modern repositories often suffer from governance problems that Git cannot solve alone.

Examples:

- Teams accidentally modify areas outside their ownership.
- Work drifts beyond its intended purpose.
- Architectural boundaries become blurred.
- Ownership becomes tribal knowledge.
- Cross-team collaboration lacks traceability.
- Repository structure relies on convention rather than enforcement.

Git provides excellent version control.

Git understands:

```text
Commits
Branches
Merges
Tags
History
```

Git does not understand:

```text
Ownership
Governance
Domains
Handoffs
Responsibilities
```

Singularity introduces these concepts as first-class citizens.

---

# Core Philosophy

Traditional Git workflows center around branches.

Singularity centers around ownership.

Every repository is organized into:

```text
Domains
    ↓
Reflections
    ↓
Lineage
    ↓
Handoffs
```

The movement of work between ownership boundaries becomes explicit, governed, and auditable.

---

# Core Concepts

| Concept            | Description                                                            |
| ------------------ | ---------------------------------------------------------------------- |
| Domain             | An ownership boundary responsible for a section of the repository.     |
| Reflection         | A governed logical branch representing a specific body of work.        |
| Tag                | A descriptive label for categorizing and finding reflections.          |
| Scope              | The bounds of a reflection's work, defined by its hierarchy, description, and owned paths. |
| Lineage            | Parent-child relationships between reflections and ownership contexts. |
| Handoff            | A governed ownership transition between domains.                       |
| Consolidation      | Applying a reflection's work to its parent logical branch.             |
| Root Context       | A top-level ownership context with no parent, such as `main` or `production`. |
| Migration          | A governed promotion between root contexts.                             |
| Workspace Context  | The active logical branch projected into the developer workspace.      |
| Workspace Snapshot | A recoverable workspace state for uncommitted work.                    |

---

# Virtual Repository Architecture

Unlike traditional repositories, Singularity separates:

```text
Developer Workspace
```

from:

```text
Managed Git Repository
```

Example:

```text
project/
├── users/
├── finance/
├── billing/
│
└── .singularity/
    ├── config/
    │   └── repository.yaml
    │
    ├── repository.db
    │
    └── repo/
        └── .git/
```

The visible workspace contains the files developers edit.

The `.singularity` directory contains:

- governance configuration
- ownership domains
- reflections
- lineage information
- handoffs
- governance events
- workspace snapshots
- managed branch mappings
- the hidden Git repository

Direct Git interaction is intentionally abstracted away.

---

# Domains

Domains are the primary ownership mechanism within Singularity.

Example:

```yaml
domains:
  users:
    paths:
      - users/**

  finance:
    paths:
      - finance/**

  billing:
    paths:
      - billing/**
```

Domains define:

- ownership
- governance boundaries
- handoff destinations
- consolidation policies
- dependency rules

A repository must define at least one domain.

---

# Reflections

A **domain** defines who owns a set of repository paths. A **reflection** is a
logical branch for a specific piece of work within that domain. Both can be
selected with `singularity checkout`.

```text
users          domain that owns users/**
└── sign-in    reflection for implementing sign-in
    └── jwt    child reflection for token handling
```

Work in `jwt` consolidates into `sign-in`, and work in `sign-in` consolidates into
`users`. If a change touches paths owned by `finance`, the **Handoff** policy
routes it to that domain. By default, approval or rejection happens in the
`finance` domain context. Its child reflections have separate contexts.

Example:

```bash
singularity reflection create \
    --name user-signin \
    --domain users \
    --description "Implement user sign-in and JWT authentication."
```

Result:

```text
main
 └── users
      └── user-signin
```

The reflection inherits ownership from its parent context. In this example,
`--domain users` selects the `users` domain branch as the parent.

Creation infers lineage from the active context. Use `--domain` to select the
owning domain when starting from the repository root. Use the required
`--description` to explain
why the reflection exists. You can also set `--priority`.

Use `singularity reflection list` to see names, domains, statuses, and parents.
It supports filters for domain, status, and text search. Use
`singularity reflection show --lineage <name-or-id>` for the full record and
its lineage. Both commands support table, JSON, and YAML output.

`singularity reflection archive --reason "Consolidated" <name-or-id>` marks
the reflection **Archived** and preserves its lineage. Permanent removal
requires `singularity reflection delete --force --reason "<reason>" <name-or-id>`.
The active reflection and parents of existing reflections are protected from
deletion. Reflection metadata is stored in `.singularity/reflections.json`.

---

# Reflection Scope and Tags

A reflection's scope comes from its position in the hierarchy, its description,
and its owned paths. Owned paths define the governance boundary for files.

```yaml
owned_paths:
  - users/auth/**
```

If JWT work needs its own governance behavior, represent it as a child
reflection under `auth`. Its position records which work it belongs to.

```text
users
└── auth
    └── jwt
```

The planned metadata model uses tags for categorization, filtering, and discovery.

```yaml
tags:
  - signin
  - jwt
```

Tags have no effect on ownership, lineage, policy inheritance, handoffs,
consolidation, or permissions.

---

# Lineage

Every reflection records its ancestry.

Example:

```text
main
 └── users
      └── user-signin
```

Lineage enables:

- traceability
- ownership tracking
- governance enforcement
- auditability

Governance decisions are based on lineage relationships rather than branch names.

---

# Managed Physical Branches

Managed Physical Branches are mandatory.

Developers work with:

```text
Logical Branches
```

Singularity manages:

```text
Physical Git Branches
```

internally.

This separation allows the governance engine to:

- maintain lineage
- enforce ownership
- orchestrate handoffs
- evolve workflows
- preserve repository integrity

without exposing implementation details to developers.

---

# Ownership Enforcement

Every logical branch operates within ownership boundaries.

Example:

```text
users
```

may modify:

```text
users/**
```

Allowed:

```text
users/login.go
users/jwt.go
```

Rejected:

```text
finance/payroll.go
billing/invoice.go
```

Violations trigger governance actions instead of silently entering repository history.

---

# Consolidation and Handoffs

**Consolidation applies a reflection's work to its parent logical branch.**
For example, consolidating `user-signin` applies its work to `users`, its
parent. Lineage determines the destination.

Select a reflection with `singularity checkout <name-or-id>`, save its work
with `singularity commit -m "Describe the change"`, then run
`singularity reflection consolidate`. See the
[reflection command guide](docs/reflection-commands.md) for usage.
The command checks lineage and domain ownership, then fast-forwards the parent
through the reflection's linear commit history. It leaves the active context in
place. When the parent has diverged or the reflection contains a merge in the
history being applied, consolidation stops and leaves both branch tips intact.

If the cross-domain strategy is **Handoff**, choose how to apply the work:

- `singularity reflection consolidate --handoff-mode wait` holds the entire
  range until every handoff is approved. This is the default.
- `singularity reflection consolidate --handoff-mode split` applies in-domain
  changes immediately and proposes handoffs for the remaining changes.

Inspect proposals with `singularity reflection show --handoffs <name-or-id>`.
After approval, rerun consolidation to apply the held changes. A rejection
leaves the held changes out of the parent. In split mode, in-domain work
already applied stays in place.

**A handoff routes work to the domain that owns it.** If `user-signin` needs
a change under `finance/`, the `users` domain sends a handoff request to
`finance` for that change. Ownership determines the destination.

## Cross-Domain Handoff Workflow

Many changes naturally cross ownership boundaries.

Consolidation proposes a handoff when committed changes belong to another domain and repository policy allows handoffs.

Example:

```bash
singularity reflection consolidate
singularity handoff list --target finance --status pending
singularity handoff reason <id> "Finance review"
```

Workflow:

```text
users
    ↓
Handoff Request
    ↓
finance
```

Handoffs may be:

```text
Pending
Approved
Rejected
Cancelled
Archived
```

Handoffs are visible from any logical context. Approval and rejection require
a reason and must be recorded from the handoff's **resolution context**, which
defaults to the destination domain branch. Optional reviews can be added from
any context. See the
[handoff command guide](docs/handoff-commands.md) for examples and lifecycle rules.

---

# Migrations

A migration promotes governed work between root contexts, such as `main` and
`production`. Migrations are part of the planned governance model.

| Transition | Where work moves |
| --- | --- |
| Consolidation | Applies work to the parent logical branch identified by lineage. |
| Handoff | Routes work across ownership boundaries to the domain responsible for it. |
| Migration | From one root context into another. |

A migration record identifies its source, destination, creator, and status.
It retains verification results and governance decisions for audit.

## Migration Verification

Verification evaluates ownership, lineage, domain approvals, dependency rules,
quality evidence, and repository policy. Every required check must pass before
the migration is eligible for approval. CI systems run tests and scans and
produce evidence. Singularity evaluates that evidence to decide whether the
promotion may proceed.

| Status | Question it answers | What happens next |
| --- | --- | --- |
| **Blocked** | Are the prerequisites satisfied right now? | A required check failed or its evidence is missing. Address the issue and verify the same migration again. |
| **Rejected** | Has an authorized reviewer decided to decline the promotion? | The decision closes the request and is recorded for audit. A later attempt requires a new migration. |

For example, a missing security scan leaves a migration **Blocked**. Once the
scan result is available, the same request can be verified again. An authorized
reviewer can **Reject** a promotion even when all required checks have passed.

---

# Workspace Contexts

The active workspace is controlled by a logical branch context.

Example:

```bash
singularity checkout users
```

The `users` context becomes active. Checkout accepts a root or protected branch,
a domain, or a reflection name or ID. It requires Git on your `PATH`.

When switching contexts:

```bash
singularity checkout finance
```

Singularity updates:

- active domain
- active reflection
- active lineage context
- workspace projection

The workspace becomes an extension of governance state rather than a direct Git working tree.

---

# Workspace Snapshots

Workspace snapshots preserve uncommitted work.

Each logical branch may maintain:

```text
One Recoverable Workspace State
```

Snapshots are not version history.

Snapshots are not commits.

Snapshots are not alternative branches.

Git remains responsible for history.

Snapshots exist solely to recover uncommitted work during context changes.

Example:

```bash
singularity checkout finance
```

If uncommitted work exists:

```text
Current Workspace State
        ↓
Saved As Snapshot
        ↓
Finance Workspace Loaded
```

Returning later allows the workspace state to be restored.

Saving a new snapshot replaces the previous snapshot for that logical branch.

Checkout automatically restores the destination's latest snapshot when its
base tree still matches the destination branch. If the branch has changed
since the snapshot was saved, checkout stops and preserves the snapshot and
current context. Files carry across contexts wherever they fit alongside the
destination's tracked files and saved workspace. The destination keeps its
own contents and saved deletions. Ownership is checked during consolidation.
Snapshots use private refs in the managed Git repository.
Tracked edits and deletions and non-ignored new files are captured. Ignored
untracked files and repository internals stay outside the snapshot.

---

# Governance Events

Every governance action is recorded.

Examples:

```text
Domain Created
Reflection Created
Handoff Requested
Handoff Approved
Policy Updated
Workspace Restored
```

Governance events provide the foundation for:

- auditing
- traceability
- reporting
- repository health

Git records source history.

Singularity records governance history.

---

# Workspace Commands

Use `singularity workspace status` to inspect local changes and
`singularity workspace diff --parent` to compare with the parent. Use
`singularity workspace reset --untracked` to preview resetting carried files
against the parent, or `--tracked` to preview restoring the reflection's
committed files. Add `--apply` to run the reset and save a recovery snapshot.
Use `singularity workspace restore` to preview recovery.

See the [workspace command guide](docs/workspace-commands.md) for details.

---

# Synchronization Model

Singularity does not run permanent background services.

Synchronization occurs on demand.

`singularity commit -m "Describe the change"` records the visible workspace in
the active reflection's Git history. Checkout snapshots use separate private
tree refs to recover uncommitted work. Consolidation checks ownership and
required handoff approvals before advancing the parent.

---

# Auditability

Every ownership transition is traceable.

Every reflection has lineage.

Every handoff records responsibility transfer.

Every policy change is preserved.

This creates a complete governance history independent of commit history.

---

# Design Goals

- Make ownership explicit.
- Enforce repository boundaries technically.
- Preserve traceable lineage.
- Govern ownership transitions.
- Eliminate reliance on naming conventions.
- Provide auditable collaboration between domains.
- Preserve Git as the source of version history.
- Keep governance separate from version control.

---

# Vision

Most development tools govern code changes.

Singularity governs ownership transitions.

Git tracks:

```text
History
```

Singularity tracks:

```text
Responsibility
```

The long-term goal is to make ownership, lineage, governance, and cross-domain collaboration explicit, enforceable, and auditable while continuing to use Git as the underlying storage engine.
