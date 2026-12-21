# Installation

Install the Singularity CLI with the desktop wizard or a terminal script. You’ll need Git on your PATH to use Singularity.

## Downloads

Choose your operating system and processor. Use **x64** for most Intel or AMD PCs and **ARM64** for Arm PCs. On a Mac, check **About This Mac** for an Intel processor or an Apple chip.

Each archive includes a terminal installer. **Wizard + terminal** also includes a graphical installer. These alpha builds have no publisher signature or Apple notarization. Compare the SHA-256 of your archive with its entry in the checksum file before opening it.

## Install the CLI

Extract the entire archive into a new folder. Keep the files together. If you have a **Terminal only** package or a computer without a desktop, use the [terminal installer](#install-from-a-terminal).

| Platform | Open from the extracted folder | Default destination |
| --- | --- | --- |
| Windows | `SingularitySetup.exe` | `%LOCALAPPDATA%\Singularity\bin` |
| macOS | `Singularity Setup.app` | `~/.local/bin` |
| Linux | `./SingularitySetup` in an X11 or XWayland session with OpenGL | `~/.local/bin` |

![Singularity Setup with a folder picker, Windows PATH option and Git status](/setup.png)

1. Check that setup detected Git. Choose a writable folder. On Windows, leave **Add to my user PATH** selected to make the CLI available in new terminals.
2. Choose **Install**. If a file already exists, check its path and select **Replace and install** or go **Back** to choose another folder.
3. Watch the percentage and current step as setup copies and verifies the CLI, saves the executable and updates PATH if requested.
4. At **100% complete**, open a new terminal after a successful Windows PATH update. Otherwise choose **Copy PATH command** and paste it into the indicated shell. In Bash or Zsh, add it to your shell profile to keep the setting. Choose **Finish**.

<details>
<summary>Preview installation progress</summary>
<img src="/setup-progress.png" alt="The installer copying the CLI with a progress bar at 64 percent" />
</details>

Setup leaves your repositories, Git identity and shell profiles alone. To see the active context and handoff counts in your prompt, [enable the shell integration](/docs/shell/).

## Install from a terminal

Use one of these scripts from the extracted folder. They write to the default destination above and replace an existing CLI there without a confirmation step.

On macOS or Linux, follow the printed PATH instructions if needed.

```bash
sh install.sh
```

On Windows, run the script from PowerShell. It updates your user PATH. Open a new terminal when it finishes.

```powershell
.\install.cmd
```

## Verify the installation

Git should print a version number and Singularity should list its commands.

```bash
git --version
singularity --help
```

Ready to try a task? Follow the [quickstart](/docs/quickstart/). Older releases such as `v0.1.0-alpha.1` have terminal installers and may lack `config`, `start`, `finish` or `shell`. Use a current package or [build from source](#build-from-source) for these commands.

## Build from source

Install Go 1.27.3 or a compatible newer toolchain. The build embeds the shell scripts, so run it at the repository root. The commands below use Bash or Git Bash.

```bash
git clone https://github.com/Programming-ark/singularity.git
cd singularity
go build -o shell/singularity .
export PATH="$PWD/shell:$PATH"
singularity --help
```

On Windows, use `go build -o shell/singularity.exe .` for the build step. If you use PowerShell, prepend the folder to the current session’s PATH with the following commands from the repository root.

```powershell
go build -o shell/singularity.exe .
$env:Path = "$PWD\shell;$env:Path"
singularity --help
```

If you installed multiple copies, run `type -a singularity` in Bash or `Get-Command singularity -All` in PowerShell to see which binary runs first.

## Build the installers and website

From the repository root, use Bash or Git Bash with Go, Python 3.10+, Node.js 24, npm and the [native build tools](https://github.com/Programming-ark/singularity/blob/main/packaging/README.md) for your system. On Windows x64, the build downloads and verifies LLVM MinGW if needed, then caches it in `dist/toolchains/`.

```bash
bash build.sh
```

This builds the CLI for all six targets, packages wizards where a native or configured cross-compiler is available, and exports the guide with its downloads to `website/out/`. Add `--terminal-only` to skip desktop builds or `--linux-docker` to build both Linux wizards with Docker. With `--packages-only` the archives go to `dist/packages/` and the website is skipped.

## Before your first commit

Singularity uses your existing Git name and email. It prompts for missing values during the first interactive commit and saves only those answers in the workspace. Your name and email appear in Git history.

After [initialization](/docs/quickstart/#initialize-a-workspace), inspect the effective settings with `singularity config`. To supply a workspace identity ahead of time, use your own details in the following command.

```bash
singularity config --name "Your Name" --email "you@example.com"
```

To change just one field, run `singularity config user.name "Your Name"` or `singularity config user.email "you@example.com"`. Omit the value to print it. These settings are local to the workspace and leave your global Git configuration unchanged.

If your installed version lacks `config`, it uses your existing Git settings. Upgrade for guided setup.
