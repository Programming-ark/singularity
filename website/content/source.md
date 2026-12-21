# Source synchronization

Publish work from a domain branch and bring changes into inactive contexts. All incoming source updates require a fast-forward.

## Publish a domain

Start with a workspace that shares the upstream root’s history. Finish your reflection, check that required reviews are complete and confirm the destination before pushing.

```bash
singularity remote show
singularity source push users
```

This pushes the `users` domain tip to `singularity/domains/users`. An unfinished reflection stays local. After a partial split only the work already applied to the domain is included.

## Open a pull request

On your Git host, choose `singularity/domains/users` as the source branch and the configured root, for example `main`, as the base. Inspect the diff and follow the project’s review process. The CLI does not create the pull request or push directly to the root.

## Pull a published domain

Switch away from the context you want to update. Make sure it has no saved work. For example, after cloning, stay on `main` and fetch the shared users domain.

```bash
singularity switch main
singularity source pull users
singularity switch users
```

The pull targets the corresponding domain branch. To bring the latest root history into that domain instead, use `source update`.

## Update from the root

After a merge, refresh the root while another context is active. Then switch back to the root and advance the inactive domain from upstream.

```bash
singularity switch users
singularity source pull main
singularity switch main
singularity source update users
```

Existing reflections keep their history. Start a new reflection from the updated domain for the next task.

## Handle divergence

An independently advanced domain or a squash merge can make fast-forwarding impossible. Preserve the local work and compare the histories on your Git host. If needed, clone into a new directory and transfer the outstanding work through review. Repeating the pull does not merge or rebase the histories.
