# Singularity

**Ownership-aware governance built on top of Git.**

Singularity models who owns each part of a repository, where work belongs, and how changes move between domains. Git stores history. Singularity uses ownership, scope, and lineage to govern changes in a projected workspace.

Instead of allowing contributors to interact directly with Git branches, Singularity manages repository state through logical branches, governance policies, and a hidden Git context. Developers work within a projected workspace while Singularity orchestrates the underlying Git operations.

---

## Why Singularity Exists

Modern repositories often suffer from common governance problems:

- Teams accidentally modify areas outside their ownership.
- Work in one reflection can drift beyond its declared scope.
- Architectural boundaries become blurred over time.
- Domain experts become bottlenecks for reviewing unrelated work.
- Repository rules rely on conventions rather than enforcement.

Git provides excellent version control but has limited understanding of repository governance.

For example, Git can protect:

- branches
- tags
- merges

But Git cannot naturally enforce policies such as:

> A finance branch may only modify files inside the finance domain.

> User-service contributors may not modify billing-service code without an approved handoff.

> A reflection may only contain changes within its domain and declared scopes.

Singularity solves this by introducing a governance layer above Git.

---

## Core Concepts

| Concept | Role |
| --- | --- |
| Domain | Owns a set of repository paths and defines a governance boundary. |
| Reflection | A logical branch for a specific body of work, linked to its parent context and domain. |
| Scope | Describes an area of work within a domain, such as sign-in or token handling. |
| Workspace context | Identifies the active logical branch and governs the files projected into the workspace. |
| Workspace snapshot | Holds one recoverable state per logical branch for uncommitted work. |
| Handoff | Routes work to the domain that owns it and tracks the request through review. |
| Lineage | Records parent relationships between logical branches and reflections. |

---

## Virtual Repository Architecture

Unlike traditional repositories, Singularity separates the developer workspace from the physical Git repository.

Planned workspace layout:

```text
project/
├── finance/
├── users/
├── billing/
└── .singularity/
    ├── repo/
    │   └── .git/
    ├── policy.yaml
    ├── domains.json
    └── branch.db
```

The workspace contains the files developers edit.

The `.singularity` directory contains:

- governance policies
- domain definitions
- branch mappings
- repository metadata
- one recoverable workspace snapshot per logical branch
- the hidden Git repository

Direct Git interaction is intentionally abstracted away to prevent governance bypass.

---

## Managed Physical Branches

Managed Physical Branches are mandatory and always enabled.

Developers work with **logical branches**:

```text
main
finance
users
billing
```

Each logical branch maps to a physical branch in the hidden Git repository.
Developers and governance policies refer to the logical branch. Singularity
manages the underlying Git ref.

This separation allows Singularity to:

- enforce governance consistently
- orchestrate cross-domain workflows
- maintain branch metadata
- support recovery operations
- preserve branch topology history
- evolve workflows without exposing complexity

Contributors never interact directly with physical branches.

---

## Domains

Domains represent ownership boundaries within a repository.
Every Singularity repository defines at least one domain during initialization.

Example:

```yaml
domains:
  finance:
    paths:
      - finance/**

  users:
    paths:
      - users/**

  billing:
    paths:
      - billing/**
```

Domains define:

- ownership
- allowed file locations
- governance boundaries
- handoff destinations

---

## Branch Governance

Logical branches are bound to one or more domains.

Example:

```text
finance
    └── finance/**
```

Allowed:

```text
finance/payroll.ts
finance/tax.ts
```

Rejected:

```text
users/profile.ts
billing/invoice.ts
```

Every commit is validated against repository policy before entering the managed Git context.

### Scope-based reflection

The planned `reflect` command creates a logical branch from the current logical
branch and records its lineage and scopes in the governance registry.

```bash
singularity reflect --name user-signin --scope signin --scope jwt
```

From the `users` branch, this would create `user-signin` with `users` as its
parent and `signin` and `jwt` as its scopes. The `users` domain defines
ownership, the scopes describe the work, and Singularity creates the managed
physical branch internally. Governance uses the recorded lineage, ownership,
policies, and scopes.

---

## Cross-Domain Handoffs

Many changes naturally cross organizational boundaries.

Instead of allowing unrestricted modification of another domain, contributors initiate handoffs.

Example:

```bash
singularity handoff users
```

In the planned workflow, this sends a handoff request to the `users` domain and
records a governance event.

```text
finance
    │
    ▼
Handoff request
    │
    ▼
users
```

Organizations may configure:

- approval requirements
- ownership workflows
- handoff expiration policies
- merge requirements
- audit requirements

Every handoff becomes a traceable governance event.

---

## Synchronization Model

Singularity intentionally avoids permanent background daemons.

The active workspace context determines which logical branch is projected into
the visible workspace and which governance policies apply to changes there.
Synchronization occurs on demand. The active managed Git commit is the
baseline for comparing the visible files with the managed repository.

In the planned workflow, `singularity status` reports changes in the current
context. `singularity commit` validates the changes against governance policy,
synchronizes approved changes into the managed repository, and records them in Git.

### Workspace Recovery

The planned snapshot workflow preserves uncommitted work across logical branch
switches. Each logical branch can have one recoverable workspace snapshot.
Saving again replaces that branch's previous snapshot. Git owns version history,
Singularity owns governance, and workspace snapshots hold uncommitted work for
recovery.

When you run `singularity checkout finance` from `users`, Singularity saves the
uncommitted `users` workspace before switching contexts and loading `finance`.
When you return to `users`, Singularity offers to restore its saved workspace
against the current branch state. If the branch has advanced and conflicts
arise, Singularity keeps the snapshot and asks you to resolve them in the
workspace. Restoring leaves the Git branch and its lineage intact.

The command interface for manually saving, restoring, or clearing snapshots is
still being designed.

---

## Auditability

Every governance action is recorded.

Examples include:

- branch creation
- branch mapping changes
- domain creation
- domain updates
- policy changes
- handoff initiation
- handoff approval
- merges
- recovery actions

This creates a complete governance history independent of individual Git commits.

---

## Example Workflow

Initialize a repository:

```bash
singularity init
```

Use `singularity init --advanced` to configure additional protected branches,
domain merge rules, and handoff settings. See the
[initialization guide](docs/initialise%20a%20signularity%20projecet.md) for both setup flows.

The rest of this example shows the planned workflow. Switch to the `finance`
workspace context:

```bash
singularity checkout finance
```

View repository status:

```bash
singularity status
```

Commit validated changes:

```bash
singularity commit
```

Initiate a cross-domain workflow:

```bash
singularity handoff users
```

View governance activity:

```bash
singularity audit
```

---

## Design Goals

- Enforce repository boundaries technically rather than socially.
- Prevent unauthorized cross-domain modifications.
- Make ownership explicit and enforceable.
- Provide traceable collaboration workflows.
- Scale repository governance without increasing complexity.
- Preserve Git's strengths while adding governance abstractions.

---

## Vision

Git provides repository history. Singularity aims to make ownership explicit
across domains, preserve the lineage of scoped work, and make cross-domain
changes traceable through handoffs and governance events.
