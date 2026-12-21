# Shell integration

Show your current context and review counts beside the working directory. The prompt reads local metadata after each command and restores your usual prompt outside Singularity.

## Bash and Git Bash

With the updated CLI on PATH, source the embedded prompt in your current terminal.

```bash
source <(singularity shell bash)
```

If you’re working from a Windows checkout, build the executable first. Change the path to match your local repository. Skip the build if your executable is current.

```bash
cd ~/projects/singularity
go build -o shell/singularity.exe .
export PATH="$PWD/shell:$PATH"
source <(singularity shell bash)
```

The shell finds the nearest workspace, including when you are in a nested directory. A sign-in task with one outgoing request looks like this.

```text
alex@laptop Singularity ~/projects/singularity (users/sign-in out:1)
$
```

## PowerShell

Run the following in a terminal where `singularity --help` lists `shell`. This loads the prompt emitted by your installed binary.

```powershell
singularity shell powershell | Out-String | Invoke-Expression
```

If you just built the Windows executable, run `$env:Path = "$PWD\shell;$env:Path"` at the repository root first.

## Read the indicators

| Segment | Meaning |
| --- | --- |
| `main` or `finance` | The current root or domain context |
| `users/sign-in` | The owning domain and active reflection |
| `in:2` | Two pending requests assigned to this exact decision context |
| `out:1` | One pending request created by this reflection |
| `approved:1` | One approval recorded for a request from this reflection |
| `rejected:1` | One rejected request from this reflection to inspect or archive |

Zero counts and closed requests are hidden. Run `singularity inbox` for IDs. If reviews have been delegated to `main`, the incoming count appears on `main` rather than on the target domain or its children.

## Enable future sessions

Add the Bash activation line to `~/.bashrc`. If the binary lives in your checkout, use its absolute directory on PATH first. For example, a Git Bash profile could contain these lines.

```bash
export PATH="$HOME/projects/singularity/shell:$PATH"
source <(singularity shell bash)
```

Reload with `source ~/.bashrc`. If a fresh Git Bash login misses the hook, check that `~/.bash_profile` sources `~/.bashrc`. In PowerShell add the PowerShell activation line to `$PROFILE` instead. Remove the lines and open a fresh terminal to disable the hook.

## Other shells

Use `singularity shell prompt` as a plain-text prompt segment. It prints nothing outside a workspace. If it prints `(singularity unavailable)`, check the [workspace metadata](/docs/troubleshooting/#workspace-not-found).
