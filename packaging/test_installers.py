"""Exercise the package formats without requiring six desktop toolchains."""

import importlib.util
import json
import os
from pathlib import Path
import plistlib
import shutil
import sys
import tarfile
import tempfile
import unittest
from unittest.mock import patch

sys.dont_write_bytecode = True
spec = importlib.util.spec_from_file_location("installers", Path(__file__).with_name("build-installers.py"))
packager = importlib.util.module_from_spec(spec)
spec.loader.exec_module(packager)


def stub_build(cwd, binary, env, flags, tags=""):
    binary.parent.mkdir(parents=True, exist_ok=True)
    binary.write_text(f"{env['GOOS']} {env['GOARCH']} {flags}", encoding="utf-8")


class Packages(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)
        self.archives = self.root / "packages"
        (self.root / "packaging").mkdir()
        for name in ("LICENSE", "packaging/install.sh", "packaging/install.cmd"):
            shutil.copyfile(packager.ROOT / name, self.root / name)
        for change in [
            patch.object(packager, "ROOT", self.root),
            patch.object(packager, "build", stub_build),
            patch.object(packager.subprocess, "check_output", return_value="linux\namd64\n"),
            patch.object(packager.sys, "platform", "linux"),
            patch.dict(os.environ, {"CC_" + t.upper().replace("-", "_"): "stub" for t in packager.TARGETS}),
        ]:
            change.start()
            self.addCleanup(change.stop)

    def run_build(self, output, *options):
        with patch.object(sys, "argv", ["build-installers.py", "--output", str(output), *options]):
            packager.main()
        return json.loads((output / "manifest.json").read_text(encoding="utf-8"))

    def test_full_assembly_and_mac_layout(self):
        native = self.run_build(self.archives, "--require-gui")
        exported = self.run_build(self.root / "downloads", "--assemble", str(self.archives))
        self.assertEqual(native, exported)
        self.assertEqual(set(packager.TARGETS), {p["target"] for p in exported["packages"]})
        self.assertTrue(all(p["wizard"] for p in exported["packages"]))
        mac = self.archives / packager.filename(native["version"], "darwin-arm64")
        with tarfile.open(mac) as tar:
            app = packager.APP
            info = plistlib.loads(tar.extractfile(f"{app}/Info.plist").read())
            self.assertEqual(info["CFBundleExecutable"], "SingularitySetup")
            self.assertTrue(tar.getmember(f"{app}/MacOS/SingularitySetup").mode & 0o111)
            self.assertTrue(tar.getmember(f"{app}/Resources/singularity").mode & 0o111)
            self.assertIn(f"{app}/Resources/singularity".encode(), tar.extractfile("install.sh").read())

    def test_terminal_archive_blocks_release(self):
        result = self.run_build(self.archives, "--terminal-only")
        self.assertFalse(any(p["wizard"] for p in result["packages"]))
        with self.assertRaisesRegex(ValueError, "SingularitySetup"):
            self.run_build(self.root / "downloads", "--assemble", str(self.archives))
        self.assertFalse((self.root / "downloads/manifest.json").exists())

    def test_mismatched_payload_blocks_packaging(self):
        with patch.object(packager, "digest", return_value="wrong"):
            with self.assertRaisesRegex(ValueError, "do not match"):
                self.run_build(self.archives, "--target", "windows-amd64", "--require-gui")


if __name__ == "__main__":
    unittest.main()
