# Existing repositories

Preview domains for a Git project, then try Singularity in a separate directory. Your current checkout and its uncommitted edits stay in place.

## Inspect the current branch

In the existing Git repository, select a local branch with at least one commit. Use the branch you want as the new workspace’s root.

```bash
git status --short
git branch --show-current
singularity analyze
```

The report counts files committed at `HEAD`. Each top-level directory gets a suggested domain. Files at the root share a domain, normally named `project`. Previewing the report creates no workspace.

## Create a workspace

Run this from the root of the existing checkout. Choose a new sibling directory. The destination must be outside the original working tree and must not already exist.

```bash
singularity analyze --create ../project-trial
cd ../project-trial
singularity status
singularity remote show
```

The new repository starts from the current branch’s committed history. Commit important work in the original project first if it belongs in the trial. Ignored and uncommitted files stay behind.

> The new origin points at your original local repository. A push can write branches there. Check the destination and permissions before publishing.

## Review the generated policy

Open `.singularity/policy.yaml`. Compare the suggested patterns with the boundaries your team actually reviews. For example, a `docs` domain might own both `docs/**` and `README.md`. A root rule of `*` would also match `README.md`, so narrow the root rule before assigning that file elsewhere.

Edit the paths for existing domains before you create tasks. Changing a domain name in YAML alone does not create its managed branch. For a completely different set of branches, revisit the [initialization choices](/docs/quickstart/#initialize-a-workspace).

## Join a configured project

If your team already published a policy to the remote, use [remote clone](/docs/remotes/#clone-a-workspace) instead of generating another one. Clone imports the team’s root branch, policy and shared files.
