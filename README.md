# Singularity

Work independently and see when a change needs another team's review.
Singularity is an alpha Git CLI. A **domain** owns file paths, a **reflection**
is a branch for one task, and a **handoff** asks another owner to review work.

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

## Shell and inbox

### Git Bash and Bash

If `singularity --help` lists `shell`, enable the prompt in your current terminal.

```bash
source <(singularity shell bash)
```

To run directly from a Windows checkout, open Git Bash and replace the
example path with your checkout directory. The build step requires Go.
Skip it if you already have an up-to-date `shell/singularity.exe`.

```bash
cd /z/projects/singular
go build -o shell/singularity.exe .
export PATH="$PWD/shell:$PATH"
source <(singularity shell bash)
```

To enable the prompt in future Git Bash sessions, add these lines to
`~/.bashrc`. Use the absolute path to your build so it works from any
directory. Omit the export if the updated CLI is already on PATH.

```bash
export PATH="/z/projects/singular/shell:$PATH"
source <(singularity shell bash)
```

Run `source ~/.bashrc` to reload it. If a new Git Bash window doesn't load
the prompt, check that your `~/.bash_profile` sources `~/.bashrc`.

### PowerShell

With the updated CLI on PATH, run the following command.

```powershell
singularity shell powershell | Out-String | Invoke-Expression
```

```text
keagile@Keagile MINGW64 /z/projects/singular (user/sign-in out:1)
$
```

The example shows the `sign-in` reflection in the `user` domain with one
outgoing request. An `in:2` count means two requests await review in this
context. Zero counts stay hidden. Outside a Singularity workspace your
usual prompt returns.

The [shell guide](shell/README.md) explains all indicators and profile setup.
Run `singularity inbox` to see requests and `singularity status` for file ownership.

## Try an existing Git project

From an ordinary Git checkout, preview the suggested domains, then optionally
create a separate workspace. Only committed files on the current branch are
imported. The original repository becomes the new workspace's Git origin.
Review the generated policy before sharing it.

```bash
singularity analyze
singularity analyze --create ../trial-workspace
cd ../trial-workspace
singularity status
```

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

singularity start sign-in --domain users --description 'Draft sign-in'

mkdir -p users
printf 'Sign-in notes\n' > users/sign-in.txt
singularity check
singularity commit -m 'Add sign-in notes'
singularity finish
```

The last command applies the committed change to the `users` domain branch.
Your active context remains `sign-in`. Use `singularity workspace status` to
see uncommitted changes and `singularity workspace diff --parent` to compare
with the parent branch.

## Connect to a Git remote

From an initialized workspace, set the origin and publish shared configuration.
The remote must already contain the source branch named by `root_branch` in
your policy. Configure your Git author name and email before publishing.

```sh
singularity remote set-origin https://github.com/example/project.git
singularity remote show
singularity push
```

`singularity push` writes `policy.yaml` and optional shared files under `config/`
to the dedicated `singularity-config` branch. Put shared files in
`.singularity/config/` locally and keep credentials outside that directory.
Each push replaces the branch tip with one snapshot commit without a parent.
The remote must allow snapshot replacement on `singularity-config`. A push
fails if the branch changes while the operation is in progress.

From a parent directory, clone into a new workspace.

```sh
singularity remote clone https://github.com/example/project.git project-workspace
```

Clone imports policy and shared configuration into `.singularity/`. The
configuration branch stays on the remote and has no local branch or tracking
ref. Source history goes into `.singularity/repo/`, and the root branch's files
appear in the workspace. Local domain and protected contexts start from that
same source commit. Omitting the directory uses the remote repository name.
Inside an existing workspace, `singularity remote clone` uses its configured
origin and creates a new directory.

Publish consolidated work with `singularity source push users`. This pushes
the users domain to `singularity/domains/users` for a pull request against
the root. Open that request on your Git host. To fast-forward from this domain
branch use `singularity source pull users`. To update a domain from upstream
root use `singularity source update users`. Update the root itself with
`singularity source pull main` (substitute your root name). Switch away from
the context being updated first. Saved work and divergence block updates.
These commands never automatically rebase reflections or merge into the root.

## Implemented

| Area | What you can do today |
| --- | --- |
| Domains | Initialize a workspace with path ownership rules and managed branches. |
| Reflections | Create a logical branch for a piece of work, inspect its lineage, archive it, or delete it. |
| Workspace | Switch contexts with recoverable snapshots, commit reflection work, and preview or apply a reset or restore. |
| Consolidation | Apply reflection commits to the parent with ownership checks. Linear, non-diverged history is required for standard consolidation. |
| Handoffs | Review locally or exchange proposals and signed decisions via Git. Wait mode holds the range until approval. Split mode can apply in-domain changes first. |
| Remotes | Set and show an origin, clone, publish configuration and synchronize domain branches. |

Checkout snapshots capture tracked edits and deletions and non-ignored new
files. Each context has one automatic checkout snapshot. The last five distinct
dirty snapshots are retained separately. On a reflection, run
`singularity history`, preview `singularity undo --snapshot 2`, then add
`--apply` to replace workspace files. Only matching base trees can be restored.
This does not reverse commits. Snapshot numbers move when new work is saved. See the [workspace guide](docs/workspace-commands.md) for recovery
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
