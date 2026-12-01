"""Build Singularity user-local installer archives and SHA-256 checksums."""

import argparse
from concurrent.futures import ThreadPoolExecutor
from hashlib import sha256
import io
import os
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile
import zipfile

PACKAGING = Path(__file__).resolve().parent
TARGETS = [(system, arch) for system in ("windows", "darwin", "linux")
           for arch in ("amd64", "arm64")]


def package(source, build_dir, output, version, system, arch):
    executable = "singularity.exe" if system == "windows" else "singularity"
    binary = build_dir / f"{system}-{arch}-{executable}"
    env = {**os.environ, "GOOS": system, "GOARCH": arch, "CGO_ENABLED": "0"}
    subprocess.run(
        ["go", "build", "-trimpath", "-buildvcs=false", "-o", str(binary), "."],
        cwd=source, env=env, check=True,
    )
    name = f"singularity-{version}-{system}-{arch}"
    license_bytes = (source / "LICENSE").read_bytes()
    if system == "windows":
        artifact = output / f"{name}.zip"
        with zipfile.ZipFile(artifact, "w", zipfile.ZIP_DEFLATED) as archive:
            archive.write(binary, executable)
            archive.write(PACKAGING / "install.cmd", "install.cmd")
            archive.writestr("LICENSE", license_bytes)
    else:
        artifact = output / f"{name}.tar.gz"
        script = (PACKAGING / "install.sh").read_bytes().replace(b"\r\n", b"\n")
        with tarfile.open(artifact, "w:gz") as archive:
            for path, content, mode in (
                (executable, binary.read_bytes(), 0o755),
                ("install.sh", script, 0o755),
                ("LICENSE", license_bytes, 0o644),
            ):
                entry = tarfile.TarInfo(path)
                entry.size = len(content)
                entry.mode = mode
                archive.addfile(entry, io.BytesIO(content))
    print(artifact.name, flush=True)
    return artifact


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--version", required=True)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--source", type=Path, default=PACKAGING.parent)
    args = parser.parse_args()
    if not re.fullmatch(r"v\d+\.\d+\.\d+(?:-[A-Za-z0-9.-]+)?", args.version):
        parser.error("--version must be a version tag such as v0.1.0-alpha.1")

    source = args.source.resolve()
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="singularity-build-") as scratch:
        build_dir = Path(scratch)
        with ThreadPoolExecutor(max_workers=2) as executor:
            jobs = [executor.submit(package, source, build_dir, output, args.version,
                                    system, arch) for system, arch in TARGETS]
            artifacts = [job.result() for job in jobs]

    with (output / "SHA256SUMS.txt").open("w", encoding="ascii", newline="\n") as checksums:
        for artifact in sorted(artifacts):
            with artifact.open("rb") as stream:
                digest = sha256(stream.read()).hexdigest()
            checksums.write(f"{digest}  {artifact.name}\n")


if __name__ == "__main__":
    main()
