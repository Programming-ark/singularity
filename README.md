# Singularity

Singularity is an alpha CLI for ownership-aware Git workflows. Define the
paths a domain owns, track work through reflections, and review proposed
changes that cross ownership boundaries.

Start in a disposable directory. Initialization creates a separate managed
Git repository with an empty initial commit under `.singularity/repo`.
Handoff decisions check the current local context and record the local OS
username. The alpha is intended for local experimentation.

## Download and install

Download the installer for your OS and processor from the
[GitHub releases page](https://github.com/Programming-ark/singularity/releases).
Installers bundle the prebuilt CLI for macOS, Windows, and Linux on x64 and
ARM64. Install Git and make sure it is on your PATH.

Extract the installer archive. On macOS or Linux, run `sh install.sh` and
follow the PATH instructions if prompted. On Windows, run `.\install.cmd`
from PowerShell, then open a fresh terminal. Run `singularity --help` to
verify the installation.

## Quickstart

These examples use Bash or Git Bash. Initialize a scratch workspace.

```sh
mkdir singularity-demo && cd singularity-demo
singularity init
```

In the wizard, choose a root branch such as `main` and select Monolith. Add
the `users` domain with `users/**` and the `finance` domain with
`finance/**`. Answer **Yes** when asked to require work to merge through its
domain branch, select **Create Handoff**, and confirm initialization.

```sh
git -C .singularity/repo config user.name 'Alpha Tester'
git -C .singularity/repo config user.email 'alpha@example.test'

singularity checkout users
singularity reflection create --name sign-in --description 'Draft sign-in'
singularity checkout sign-in

mkdir -p users
printf 'Sign-in notes\n' > users/sign-in.txt
singularity commit -m 'Add sign-in notes'
singularity reflection consolidate
```

The last command applies the committed change to the `users` domain branch.
Your active context remains `sign-in`. Use `singularity workspace status` to
see uncommitted changes and `singularity workspace diff --parent` to compare
with the parent branch.

## Implemented

| Area | What you can do today |
| --- | --- |
| Domains | Initialize a workspace with path ownership rules and managed branches. |
| Reflections | Create a logical branch for a piece of work, inspect its lineage, archive it, or delete it. |
| Workspace | Switch contexts with recoverable snapshots, commit reflection work, and preview or apply a reset or restore. |
| Consolidation | Apply reflection commits to the parent with ownership checks. Linear, non-diverged history is required for standard consolidation. |
| Handoffs | Propose cross-domain changes and record local approvals and rejections. Wait mode holds the range until approval. Split mode can apply in-domain changes first. |

Checkout snapshots capture tracked edits and deletions and non-ignored new
files. Each context has one saved snapshot. Saving again replaces the prior
snapshot. See the [workspace guide](docs/workspace-commands.md) for recovery
behavior and limits.

- [Reflection commands](docs/reflection-commands.md)
- [Handoff commands](docs/handoff-commands.md)
- [End-to-end examples](playground/README.md)
- [Documentation website source](website/README.md)

## Planned work

- Reflection tags for categorization and discovery.
- Migrations between root contexts, with ownership, policy, and CI evidence
  evaluated before promotion.
- Broader governance event coverage and reporting.

The [design draft](docs/design.speec.md) contains proposals and architecture
notes. Use the command guides for current CLI behavior.

## Long-term direction

Make ownership and responsibility traceable as work moves between teams.
Git records source history. Singularity aims to record and verify the
governance decisions that accompany it.

## Alpha feedback

Open an [issue](https://github.com/Programming-ark/singularity/issues) with
the commit or version you tried, your OS, and the commands to reproduce the
behavior.
