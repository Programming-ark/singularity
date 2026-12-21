# Building Singularity installers

Run `bash build.sh` from the repository root with Bash or Git Bash. The script
compiles the CLI for Windows, macOS and Linux on x64 and ARM64, adds native
Fyne setup programs where available, and builds the static documentation.
It defaults to `v0.1.0-dev`. Use `bash build.sh --help` for options.

## What to install

Use Go 1.27.3 or newer, Python 3.10 or newer, Git and, for the site, Node.js 24
and npm. The first site build runs `npm ci` if dependencies are missing.
After a lockfile change run `npm ci` inside `website/`. Ordinary CLI builds
use `CGO_ENABLED=0`. The wizard has its own Go module under `packaging/wizard/`
and uses CGO for native graphics.

| Builder | Desktop prerequisites |
| --- | --- |
| Windows x64 | If the target compilers are missing, the build fetches [LLVM MinGW](https://github.com/mstorsjo/llvm-mingw/releases/tag/20261215), verifies the pinned SHA-256 and caches the toolchain in `dist/toolchains/`. It supports x64 and ARM64 and only changes PATH for the build. |
| Linux | Use a C compiler, pkg-config, OpenGL and X11 headers. On Ubuntu run `sudo apt-get install build-essential pkg-config libgl1-mesa-dev xorg-dev`. Use the native CPU architecture or the Docker option below. |
| macOS | Install the Xcode command-line tools with `xcode-select --install`. The build uses the Apple SDK for both architectures and verifies the ad hoc signature on each app bundle. |

The Linux wizard needs an X11 or XWayland session with OpenGL at runtime.
Use the terminal script on a headless machine. The alpha installers do not
have a publisher signature or Apple notarization.

## Choose the outputs

```bash
bash build.sh
bash build.sh --terminal-only
bash build.sh --linux-docker
bash build.sh --target windows-amd64 --require-gui --packages-only
```

- The first command puts executables in `dist/bin/<target>/`, the download
  index, archives and checksums in `website/public/downloads/` and the
  deployable website in `website/out/`. Serve that entire export at the site root.
- `--terminal-only` builds all selected CLI archives with their terminal
  installers and skips the graphics toolchains.
- `--linux-docker` uses Docker with Linux containers and BuildKit. It vendors
  the wizard module in a temporary directory, then uses a Linux x64 builder
  with native and ARM64 compilers. It can be combined with `--target`.
- `--packages-only` skips Node.js and the website. The download index and
  archives go to `dist/packages/`. Each invocation lists only its selected
  archives in `manifest.json` and `SHA256SUMS.txt`.
- Repeat `--target` to select a subset of `windows-amd64`, `windows-arm64`,
  `darwin-amd64`, `darwin-arm64`, `linux-amd64` and `linux-arm64`.
- `--require-gui` fails if any selected target lacks a wizard. By default
  cross-target archives without a configured compiler are labeled
  **Terminal only**. If a selected compiler fails, the build stops.
- To use your own compiler, set the corresponding variable, for example
  `CC_WINDOWS_ARM64=aarch64-w64-mingw32-gcc`. The convention is
  `CC_<OS>_<ARCH>` in uppercase. Supply the target SDK and libraries as
  described in [Fyne’s cross-compilation guide](https://docs.fyne.io/started/cross-compiling/).

## What ships

Every ZIP or tarball includes the CLI, a terminal script and the license.
Extract everything together. The Windows wizard is `SingularitySetup.exe`,
the Linux wizard is `SingularitySetup`, and macOS uses `Singularity Setup.app`
with the CLI inside `Contents/Resources/`. On macOS `install.sh` can read
either that resource or a standalone CLI from a terminal-only archive.

The build binds the SHA-256 of the exact CLI to the wizard. A standalone
`go build` in the wizard module lacks that value. Build installable packages
with the root script. During setup, the wizard verifies the CLI while staging
it in the selected folder. A mismatch leaves the existing installation intact.
The bar measures bytes copied through 85%, then reports checksum verification,
saving the executable, installing it and any requested Windows PATH update.
If that update fails, the installed CLI stays in place and setup offers
a PowerShell command for the current session.

The terminal scripts replace the executable directly. Verify your downloaded
archive against `SHA256SUMS.txt` before using either route.

## Release builds

Run **Build installers and publish alpha** in GitHub Actions. Leave the tag
blank for a build of the selected revision with no publication. The workflow
builds on Windows, macOS and two Linux runners, requires a wizard on every
target, and uploads a `website` artifact containing the guide and downloads.

To reproduce assembly locally, collect the six archives from the same revision
and version into `incoming/`. Run the following from the repository root.

```bash
bash build.sh --version v0.1.0-dev --assemble incoming
```

Assembly checks each archive, including the presence of the matching CLI and
wizard, before generating the index. The website build checks the exported
links and checksums. Assembly needs Python, Node.js and npm. It reuses the
native binaries.

Supplying an existing tag such as `v0.1.0-alpha.2` to the workflow publishes a
GitHub prerelease. The tag must include the new build script. Both **Tests**
and **CLI Playground** must have passed for its commit. The workflow checks
the tag again before publication. Deploying the site is a separate step.

## Tests

```bash
go test ./...
(cd packaging/wizard && go test -tags ci ./...)
python3 packaging/test_installers.py
```

The Tests workflow builds the guide with a native Linux download on pushes
and pull requests. It runs `packaging/test-linux-setup.sh` under Xvfb to open
the wizard, install the CLI and compare the installed file with the archive.
The release workflow runs this test on both Linux architectures.

The Fyne tests exercise file installation and render the wizard screens
using a headless driver. To refresh the guide image, run the wizard tests
with `WIZARD_PREVIEWS` set to an existing output directory. Copy `setup-0.png`
and `setup-2.png` to `website/public/setup.png` and `website/public/setup-progress.png`.
The replacement screen can show local folder names.
