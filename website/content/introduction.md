# Introduction

Singularity is a Git CLI for teams that share a codebase. It tracks who owns each path and routes changes across those boundaries for review.

## Why Singularity?

Imagine you’re adding a sign-in flow. Most of your work lives in `users/`, but one change touches a report in `finance/`. Who needs to review it? Can the rest of the work move forward?

With Singularity, you define **domains** for each area of the project. When you finish a task, Singularity checks the paths you changed and creates a **handoff** for each other domain involved. You can wait for every review or apply your own domain’s changes first.

## Core concepts

A Singularity workspace has a managed Git repository in `.singularity/repo`. You work with the files in the workspace root. Singularity keeps track of which logical branch, or **context**, those files belong to.

| Term | Meaning in the sign-in example |
| --- | --- |
| [Domain](/docs/domains/) | The `users` domain owns the paths matched by `users/**`. |
| [Reflection](/docs/reflections/) | A task branch named `sign-in` starts from `users`. It remembers that parent. |
| [Consolidation](/docs/consolidation/) | Committed work moves from `sign-in` into its parent after ownership checks. |
| [Handoff](/docs/handoffs/) | A request asks the owner of `finance/report.txt` to review that part of the change. |
| [Snapshot](/docs/recovery/) | A local copy of unfinished work lets you return to `sign-in` after switching contexts. |

## The daily workflow

Start with a [current installation](/docs/installation/). If your CLI lacks `start` or `finish`, follow the [quickstart](/docs/quickstart/) with the longer commands.

In a workspace with a `users` domain, start from the root context. Create a reflection and make a small edit.

```bash
singularity start sign-in --domain users
mkdir -p users
printf 'Sign-in notes\n' > users/sign-in.txt
singularity status
```

Check which paths need review, save your work, then consolidate it into the parent. Your active context stays on `sign-in`.

```bash
singularity check
singularity commit -m "Add sign-in notes"
singularity finish
```

Consolidation is local. To share a domain branch and open a pull request, follow [Source synchronization](/docs/source/).

## Where to start

- **Trying the CLI for the first time?** [Install Singularity](/docs/installation/) and [complete the quickstart](/docs/quickstart/) in a disposable directory.
- **Already have a Git project?** [Preview its ownership map](/docs/existing-projects/) and create a separate workspace from the current branch.
- **Reviewing someone’s work?** [Open your inbox](/docs/inbox/) and [review a handoff](/docs/reviews/).
- **Looking up a command?** Use the [CLI reference](/docs/commands/) or search for a flag like `--handoff-mode`.

> Singularity is in alpha. This guide follows the current source tree. Some commands may be missing from an older installer. Check `singularity --help` before starting.
