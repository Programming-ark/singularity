# Domains and ownership

A domain groups paths that share a reviewer and a parent branch. Start with the boundaries people use when deciding who should review a change.

## Map paths to owners

A small application might keep all sign-in code in `users/` and all reports in `finance/`. In the setup wizard, create a domain for each. The resulting policy includes a mapping like this.

```yaml
domains:
  users:
    paths: ["users/**"]
  finance:
    paths: ["finance/**"]
cross_domain:
  strategy: handoff
```

Paths are relative to the workspace root. The CLI tests each path against every domain. A changed file needs exactly one owner. Two matching patterns inside one domain are fine.

## Choose patterns

| Pattern | Example match | Example outside the rule |
| --- | --- | --- |
| `README.md` | `README.md` | `docs/README.md` |
| `users/*` | `users/login.go` | `users/api/login.go` |
| `users/**` | `users/api/login.go` | `finance/login.go` |
| `**/*.md` | `docs/start.md` | `docs/start.txt` |

A single star stays within a path segment. A double star used as a whole segment matches zero or more segments. Use forward slashes on every platform. Patterns have no priority order. For example, `**/*.md` in one domain overlaps `users/**` in another on `users/start.md`.

## Check your edits

Run these commands from an active reflection after editing a file.

```bash
singularity status
singularity check
```

The check exits nonzero when an uncommitted path needs review. Look for the owner, a required handoff, a policy block, or an ambiguous or unowned path. If a file moved between domains, consider both its old and new paths.

> A clean check after a commit says there are no outstanding workspace edits to flag. Consolidation still evaluates the entire committed range.

## Set the review route

Select **Create Handoff** during initialization to route changes to other owners. **Reject Merge** stops cross-domain consolidation without creating requests. Neither option allows unowned paths through. To change where approval happens, see [Policy reference](/docs/policy/#review-routing).
