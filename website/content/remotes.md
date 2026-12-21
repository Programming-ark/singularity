# Git remotes

Use a common Git origin to share the ownership policy, source branches and review requests. Each has a separate publishing command.

## Choose an origin

Start from an initialized workspace. The remote should already contain the source branch named by `root_branch`. Replace the example URL with your repository.

```bash
singularity remote set-origin https://github.com/example/project.git
singularity remote show
```

Verify the URL before a push. If the project already has source history, use [existing repositories](/docs/existing-projects/) or clone the configured remote. Setting an origin alone does not connect the empty commit created by `init` to an unrelated source history.

## Publish configuration

Review `.singularity/policy.yaml` and any optional shared files under `.singularity/config/`. Keep credentials, private keys and machine-specific trust files out of these paths. A Git author must be configured.

```bash
singularity push
```

This publishes one parentless snapshot commit on `singularity-config`. Each subsequent push replaces the branch tip. The remote must allow this replacement. If the tip changes during publication, the push fails. Coordinate with the other publisher before retrying.

## Clone a workspace

From a parent directory, clone the project into a new destination. Omitting the destination uses the repository name.

```bash
singularity remote clone https://github.com/example/project.git project-workspace
cd project-workspace
singularity remote show
singularity status
```

The root files appear in the new directory. The policy and shared files live under `.singularity/`. The configuration branch stays on the remote. All local domain and protected contexts start at the source root commit. Pull a published domain branch separately if needed.

## Know what gets shared

| Command | Remote branch | Contents |
| --- | --- | --- |
| `singularity push` | `singularity-config` | Policy and shared configuration |
| [source push users](/docs/source/) | `singularity/domains/users` | Committed history of the users domain |
| [handoff publish ID](/docs/signed-reviews/) | `singularity/handoffs/ID` | Proposal with source history or a signed decision |

A fresh clone does not import your local reflections, unfinished snapshots or inbox. Configuration changes made after cloning also require coordination. Source updates do not refresh policy files.
