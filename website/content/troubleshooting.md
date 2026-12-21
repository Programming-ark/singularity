# Troubleshooting

Start with the smallest inspection that explains the failure. Keep local edits and pending decisions intact while you investigate.

## Command not found

Open a fresh terminal after installation. Verify `git --version` and `singularity --help`. If only a recent command is missing, check whether the shell found an older binary.

```bash
type -a singularity
singularity shell prompt
```

On PowerShell use `Get-Command singularity -All`. If an older release appears first, move the current installation folder earlier on PATH.

## Workspace not found

Run `singularity status` from the folder containing `.singularity/policy.yaml`. The prompt and inbox can discover a workspace from subdirectories even when a write command requires the root. Check that `.singularity/repo` is present and readable. Avoid reinitializing over an existing workspace.

If the prompt stays empty outside a workspace, that is expected. If the shell hook is missing after reopening Git Bash, check [future sessions](/docs/shell/#enable-future-sessions).

## Commit failed

If the CLI requires an active reflection, enter one with `singularity switch NAME`. Use `singularity workspace status` to check for changes. A clean workspace has nothing new to capture.

If Git cannot identify an author, inspect your settings and supply your actual name and email for this workspace. In a script, configure both fields before the commit.

```bash
singularity config
singularity config --name "Your Name" --email "you@example.com"
```

If the CLI does not recognize `config`, check your installed version and [upgrade the CLI](/docs/installation/#downloads).

## Consolidation blocked

Run `singularity inbox` and `singularity reflection show --handoffs NAME`. Pending requests need a decision. Approved requests can require a fresh review after policy changes. If a path has no owner or multiple owners, inspect both sides of any rename and correct the [patterns](/docs/domains/#choose-patterns).

If no request exists and the CLI reports non-linear history, inspect the parent and reflection with `singularity reflection show --lineage NAME`. Independent parent changes can prevent fast-forwarding. Preserve the work before creating a fresh task from the updated parent.

## Cannot approve a handoff

Check the exact resolution context with `singularity handoff show HANDOFF_ID`. Switch there, verify your OS account is permitted and include a nonempty reason. A request targeting finance may require a decision on main.

For a failed remote decision, confirm the policies match byte for byte. Check the signer’s fingerprint against `reviewer_keys` and verify the requester’s Git trust configuration. See [Signed reviews](/docs/signed-reviews/).

## Recovery or update refused

An older snapshot base cannot be restored over a different committed tree. Use `singularity history` to look for a compatible point. If an incoming source update is blocked by saved work, return to that context and preserve the edits first. Only update an inactive context.

If the upstream and local commits diverged, [compare histories](/docs/source/#handle-divergence) before deciding how to transfer changes.

## Report a problem

[Open a GitHub issue](https://github.com/Programming-ark/singularity/issues/new) with your OS, installed release or source commit, the commands used and the exact error. Remove secrets, private paths and confidential diffs from the example.
