# Singularity

Work independently and see when a change needs another team's review.
Singularity is an alpha Git CLI. A **domain** owns file paths, a **reflection**
is a branch for one task, and a **handoff** asks another owner to review work.

Start in a disposable directory. Initialization creates a separate managed
Git repository with an empty initial commit under `.singularity/repo`.
Handoff decisions check the current local context and record the local OS
username. The alpha is intended for local experimentation.

## Download and install

Install Git and check `git --version`. Choose your OS and processor (x64 or
ARM64) under **Downloads** in the guide
or on [GitHub releases](https://github.com/Programming-ark/singularity/releases).
Compare the archive's SHA-256 with `SHA256SUMS.txt` and extract all files
together. Alpha builds have no publisher signature or Apple notarization.

| OS | Desktop wizard | Terminal installer | Default folder |
| --- | --- | --- | --- |
| Windows | `SingularitySetup.exe` | `.\install.cmd` in PowerShell | `%LOCALAPPDATA%\Singularity\bin` |
| macOS | `Singularity Setup.app` | `sh install.sh` | `~/.local/bin` |
| Linux | `./SingularitySetup` | `sh install.sh` | `~/.local/bin` |

For **Wizard + terminal** packages, choose a folder and click **Install**.
Windows can add the folder to your user PATH. Setup asks before replacing
an existing file. The progress bar tracks bytes copied and the remaining
steps, including checksum verification. At **100% complete**, use **Copy PATH
command** if offered. In Bash or Zsh, add it to your profile if needed.

For **Terminal only** packages, older releases or headless machines, run
the script in the extracted directory. It replaces the CLI in the default
folder. Follow the PATH instructions and open a new terminal.

Check `singularity --help`. If an older release lacks `start`, `finish`,
`config` or `shell`, build the current CLI with `go build -o shell/singularity .`
(`shell/singularity.exe` on Windows) and add the `shell` folder to PATH.

## Build the CLI, installers and website

Use Bash or Git Bash from the repository root with Go 1.27.3+, Python 3.10+,
Node.js 24, npm and the [native Fyne build tools](packaging/README.md).
On Windows x64 the build downloads and verifies LLVM MinGW if needed.
It caches the compiler under `dist/toolchains/` for future builds.

```bash
bash build.sh
```

This compiles the CLI into `dist/bin/<target>/` for all six targets and
exports the documentation to `website/out/`. The [installation guide](website/content/installation.md)
links to the generated archives and SHA-256 checksums under `website/out/downloads/`
when rendered on the site. Native builds include the wizard. Cross-target
builds include it when a suitable compiler is configured.

Use `bash build.sh --terminal-only` to skip graphics dependencies,
`--linux-docker` to build both Linux wizards with Docker, or `--packages-only`
to write `dist/packages/` and skip the site. See the
[packaging guide](packaging/README.md) for release builds that require
a wizard in every archive.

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
cd ~/projects/singularity
go build -o shell/singularity.exe .
export PATH="$PWD/shell:$PATH"
source <(singularity shell bash)
```

To enable the prompt in future Git Bash sessions, add these lines to
`~/.bashrc`. Use the absolute path to your build so it works from any
directory. Omit the export if the updated CLI is already on PATH.

```bash
export PATH="$HOME/projects/singularity/shell:$PATH"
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
alex@laptop Singularity ~/projects/singularity (user/sign-in out:1)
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

## Commit identity

Singularity uses your existing Git name and email. If either is missing,
the first interactive `singularity commit` asks only for what it needs.
It saves your answers in this workspace. These values appear in Git history.

Use `singularity config` to inspect the effective values. To set both up
front for this workspace, including in scripts, run the following command
with your own details.

```sh
singularity config --name "Your Name" --email "you@example.com"
```

To change just one value, use `singularity config user.name "Your Name"`
or `singularity config user.email "you@example.com"`. Omit the value to read
it. Global Git settings and other repositories are unchanged. These
commands require a build with `config` listed in `singularity --help`.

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
