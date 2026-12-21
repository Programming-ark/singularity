"""Build CLI archives, native Fyne wizards and the website download index."""

import argparse
from concurrent.futures import ThreadPoolExecutor
from hashlib import sha256
import json
import os
from pathlib import Path
import plistlib
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
from urllib.request import urlopen
import zipfile

ROOT = Path(__file__).resolve().parents[1]
TARGETS = [f"{system}-{arch}" for system in ("windows", "darwin", "linux")
           for arch in ("amd64", "arm64")]
APP = "Singularity Setup.app/Contents"
SETUP = {"windows": "SingularitySetup.exe", "linux": "SingularitySetup",
         "darwin": f"{APP}/MacOS/SingularitySetup"}


def digest(path):
    h = sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def filename(version, target):
    suffix = "zip" if target.startswith("windows-") else "tar.gz"
    return f"singularity-{version}-{target}.{suffix}"


def build(cwd, binary, env, flags, tags=""):
    binary.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(["go", "build", "-tags", tags, "-trimpath", "-buildvcs=false",
                    "-ldflags", "-s -w " + flags, "-o", str(binary), "."],
                   cwd=cwd, env=env, check=True)


def windows_compilers(targets):
    """Provide both Windows toolchains without changing the user's PATH."""
    compilers = {"windows-amd64": "x86_64-w64-mingw32-gcc",
                 "windows-arm64": "aarch64-w64-mingw32-gcc"}
    needed = {target: cc for target, cc in compilers.items() if target in targets and
              not os.environ.get("CC_" + target.upper().replace("-", "_"))}
    if not needed:
        return
    if not all(shutil.which(cc) for cc in needed.values()):
        name = "llvm-mingw-20261215-ucrt-x86_64"
        url = f"https://github.com/mstorsjo/llvm-mingw/releases/download/20261215/{name}.zip"
        expected = "3a8a99a53ba23f48e8f9c41214e3170a97aeb1b0b7d9dd2eb4e2c514669a2797"
        cache = ROOT / "dist/toolchains"
        cache.mkdir(parents=True, exist_ok=True)
        if not (cache / name).is_dir():
            with tempfile.TemporaryDirectory(dir=cache) as temp:
                archive = cache / (name + ".zip")
                if not archive.exists():
                    print(f"Downloading {name} for Windows setup", flush=True)
                    archive = Path(temp) / "compiler.zip"
                    with urlopen(url, timeout=120) as response, archive.open("wb") as out:
                        shutil.copyfileobj(response, out)
                if digest(archive) != expected:
                    raise ValueError("LLVM MinGW archive failed verification")
                with zipfile.ZipFile(archive) as z:
                    z.extractall(temp)
                (Path(temp) / name).rename(cache / name)
        os.environ["PATH"] = str(cache / name / "bin") + os.pathsep + os.environ["PATH"]
    for target, cc in needed.items():
        os.environ["CC_" + target.upper().replace("-", "_")] = cc


def vendor_wizard(destination):
    source = ROOT / "packaging/wizard"
    for path in source.iterdir():
        if path.suffix in {".go", ".mod", ".sum"}:
            shutil.copyfile(path, destination / path.name)
    subprocess.run(["go", "mod", "vendor"], cwd=destination, check=True)


def mac_bundle(folder, version):
    contents = folder / APP
    info = {
        "CFBundleExecutable": "SingularitySetup",
        "CFBundleIdentifier": "io.singularity.setup",
        "CFBundleName": "Singularity Setup",
        "CFBundlePackageType": "APPL",
        "CFBundleShortVersionString": version[1:].split("-")[0],
        "CFBundleVersion": "1",
        "NSHighResolutionCapable": True,
    }
    (contents / "Info.plist").write_bytes(plistlib.dumps(info))
    if sys.platform == "darwin":
        subprocess.run(["codesign", "--force", "--sign", "-", str(contents.parent)], check=True)
        subprocess.run(["codesign", "--verify", "--strict", str(contents.parent)], check=True)


def package(target, args, host, staging):
    system, arch = target.split("-")
    env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0")
    cli = "singularity.exe" if system == "windows" else "singularity"
    binary = ROOT / "dist" / "bin" / target / cli
    build(ROOT, binary, env, "")
    folder = staging / target
    folder.mkdir()
    compiler = os.environ.get("CC_" + target.upper().replace("-", "_"))
    native = target == host or (system == "darwin" and host.startswith("darwin-"))
    docker = args.linux_docker and system == "linux"
    gui = not args.terminal_only and (native or bool(compiler) or docker)
    if args.require_gui and not gui:
        raise RuntimeError(f"Missing compiler for {target}. Build on the target OS or set CC_{system.upper()}_{arch.upper()}.")

    if gui:
        env["CGO_ENABLED"] = "1"
        if compiler:
            env["CC"] = compiler
        flags = f"-X main.version={args.version} -X main.expectedDigest={digest(binary)}"
        if system == "windows":
            flags += " -H=windowsgui"
        if docker:
            subprocess.run(["docker", "build", "--platform=linux/amd64",
                            "-f", str(ROOT / "packaging/linux.Dockerfile"),
                            "--build-arg", "ARCH=" + arch, "--build-arg", "FLAGS=-s -w " + flags,
                            "--output", str(folder), str(args.vendor)], check=True)
        else:
            build(ROOT / "packaging/wizard", folder / SETUP[system], env, flags,
                  "x11" if system == "linux" else "")

    dest = folder / APP / "Resources" if gui and system == "darwin" else folder
    dest.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(binary, dest / cli)
    (dest / cli).chmod(0o755)
    if gui and system == "darwin":
        mac_bundle(folder, args.version)

    script = "install.cmd" if system == "windows" else "install.sh"
    data = (ROOT / "packaging" / script).read_bytes().replace(b"\r\n", b"\n")
    (folder / script).write_bytes(data.replace(b"\n", b"\r\n") if system == "windows" else data)
    shutil.copyfile(ROOT / "LICENSE", folder / "LICENSE")
    archive = staging / filename(args.version, target)
    files = sorted(p for p in folder.rglob("*") if p.is_file())
    if system == "windows":
        with zipfile.ZipFile(archive, "w", zipfile.ZIP_DEFLATED) as z:
            for path in files:
                z.write(path, path.relative_to(folder))
    else:
        with tarfile.open(archive, "w:gz") as tar:
            for path in files:
                entry = tar.gettarinfo(str(path), path.relative_to(folder).as_posix())
                entry.mode = 0o755 if path.name in (cli, script, "SingularitySetup") else 0o644
                with path.open("rb") as stream:
                    tar.addfile(entry, stream)
    return archive


def inspect(archive, target, require_gui):
    system = target.split("-")[0]
    setup = SETUP[system]
    if system == "windows":
        script, cli = "install.cmd", "singularity.exe"
        with zipfile.ZipFile(archive) as z:
            files = {item.filename: z.read(item) for item in z.infolist()}
    else:
        script, cli = "install.sh", "singularity"
        with tarfile.open(archive) as tar:
            files = {}
            for item in tar:
                if not item.isfile():
                    raise ValueError(f"Unexpected archive entry {item.name}")
                if item.name in (script, setup, cli, f"{APP}/Resources/singularity") and not item.mode & 0o111:
                    raise ValueError(f"{item.name} is not executable")
                files[item.name] = tar.extractfile(item).read()
    gui = setup in files
    required = {script, "LICENSE"}
    if gui and system == "darwin":
        cli = f"{APP}/Resources/singularity"
        required.add(f"{APP}/Info.plist")
    required.add(cli)
    if require_gui or gui:
        required.add(setup)
    missing = required - files.keys()
    if missing:
        raise ValueError(f"{archive.name} lacks {sorted(missing)}")
    if gui and sha256(files[cli]).hexdigest().encode("ascii") not in files[setup]:
        raise ValueError(f"Wizard and CLI do not match in {archive.name}")
    return {"target": target, "file": archive.name, "wizard": gui, "sha256": digest(archive)}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--version", default="v0.1.0-dev", help="package version (default v0.1.0-dev)")
    parser.add_argument("--output", type=Path, default=ROOT / "dist/packages", help=argparse.SUPPRESS)
    parser.add_argument("--target", action="append", choices=TARGETS, help="repeat to select platforms (default all)")
    parser.add_argument("--linux-docker", action="store_true", help="build both Linux wizards in Docker")
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--terminal-only", action="store_true", help="skip all graphical builds")
    modes.add_argument("--require-gui", action="store_true", help="fail unless every package includes a wizard")
    modes.add_argument("--assemble", type=Path, help="combine all six native wizard packages from a directory")
    args = parser.parse_args()
    if not re.fullmatch(r"v\d+\.\d+\.\d+(?:-[A-Za-z0-9.-]+)?", args.version):
        parser.error("expected a version like v0.1.0-alpha.2")
    if args.linux_docker and (args.assemble or args.terminal_only):
        parser.error("--linux-docker needs a graphical build")
    if args.assemble and args.target:
        parser.error("--assemble requires the complete platform set")
    targets = sorted(set(args.target or TARGETS))
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="sg-build-") as tmp:
        staging = Path(tmp)
        if args.assemble:
            archives = [args.assemble / filename(args.version, target) for target in targets]
        else:
            if args.linux_docker and any(t.startswith("linux-") for t in targets):
                args.vendor = staging / "wizard"
                args.vendor.mkdir()
                vendor_wizard(args.vendor)
            host = "-".join(subprocess.check_output(["go", "env", "GOHOSTOS", "GOHOSTARCH"], text=True).split())
            if host == "windows-amd64" and not args.terminal_only:
                windows_compilers(targets)
            with ThreadPoolExecutor(max_workers=2) as executor:
                jobs = [executor.submit(package, target, args, host, staging) for target in targets]
                archives = [job.result() for job in jobs]
        packages = [inspect(a, t, args.require_gui or args.assemble) for a, t in zip(archives, targets)]
        for archive, info in zip(archives, packages):
            if archive.resolve() != output / archive.name:
                shutil.copyfile(archive, output / archive.name)
            print(archive.name, "wizard + terminal" if info["wizard"] else "terminal only")
        (output / "SHA256SUMS.txt").write_bytes("".join(
            f"{p['sha256']}  {p['file']}\n" for p in packages).encode("ascii"))
        (output / "manifest.json").write_text(json.dumps(
            {"version": args.version, "packages": packages}, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    try:
        main()
    except (RuntimeError, ValueError, OSError, subprocess.CalledProcessError) as error:
        sys.exit(f"Build failed: {error}")
