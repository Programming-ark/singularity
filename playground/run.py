"""Exercise the built CLI in isolated workspaces and retain a trace per case."""

import argparse
from datetime import datetime, timezone
import json
import os
from pathlib import Path
from queue import Empty, Queue
import shlex
import shutil
import subprocess
import sys
import tempfile
from threading import Thread
import time
import traceback


FIXTURES = Path(__file__).resolve().parent / "fixtures"
ENV = {**os.environ, "TERM": "dumb", "NO_COLOR": "1"}


class Lab:
    def __init__(self, binary, root, logs):
        self.binary = binary
        self.root = root
        self.logs = logs
        self.template = root / "template"
        self.workspace = self.template
        self.log = None
        self.step = 0
        self.results = []

    def trace(self, text):
        stamp = datetime.now(timezone.utc).isoformat(timespec="seconds")
        line = f"[{stamp}] {text}"
        print(line, flush=True)
        print(line, file=self.log, flush=True)

    def output(self, text):
        for line in text.splitlines():
            print(f"| {line}", flush=True)
            print(f"| {line}", file=self.log, flush=True)

    def check(self, description, actual, expected):
        self.trace(f"assert {description}: expected {expected!r}; got {actual!r}")
        if actual != expected:
            raise AssertionError(description)

    def start(self, args):
        self.step += 1
        self.trace(f"step {self.step} [{self.workspace.name}] $ {shlex.join(args)}")

    def command(self, *args, expected_error=None):
        self.start(args)
        try:
            process = subprocess.run(
                args, cwd=self.workspace, env=ENV, stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT, encoding="utf-8", errors="replace",
                timeout=90, check=False,
            )
        except subprocess.TimeoutExpired as error:
            if error.stdout:
                self.output(error.stdout.decode("utf-8", errors="replace"))
            raise
        self.output(process.stdout)
        self.trace(f"exit {process.returncode}")
        if expected_error is None:
            if process.returncode != 0:
                raise AssertionError(f"{shlex.join(args)} failed")
        elif process.returncode == 0 or expected_error not in process.stdout:
            raise AssertionError(f"expected a refusal containing {expected_error!r}")
        return process.stdout.strip()

    def sg(self, *args, **kwargs):
        return self.command(str(self.binary), *args, **kwargs)

    def git(self, *args):
        return self.command("git", "-C", ".singularity/repo", *args)

    def interactive(self, args, answers):
        args = [str(self.binary), *args]
        self.start(args)
        with subprocess.Popen(
            args, cwd=self.workspace, env=ENV, stdin=subprocess.PIPE,
            stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
        ) as process:
            received = Queue()

            def collect():
                while chunk := os.read(process.stdout.fileno(), 4096):
                    received.put(chunk)
                received.put(None)

            reader = Thread(target=collect, daemon=True)
            reader.start()
            pending = b""
            deadline = time.monotonic() + 90

            def receive(prompt):
                try:
                    return received.get(timeout=max(0, deadline - time.monotonic()))
                except Empty as error:
                    self.output(pending.decode("utf-8", errors="replace"))
                    raise TimeoutError(f"waiting for {prompt!r}") from error

            try:
                for prompt, answer in answers:
                    marker = prompt.encode()
                    while marker not in pending:
                        chunk = receive(prompt)
                        if chunk is None:
                            self.output(pending.decode("utf-8", errors="replace"))
                            raise AssertionError(f"CLI exited before prompt {prompt!r}")
                        pending += chunk
                    position = pending.index(marker) + len(marker)
                    self.output(pending[:position].decode("utf-8", errors="replace"))
                    pending = pending[position:]
                    self.trace(f"answer {answer!r}")
                    process.stdin.write((answer + "\n").encode())
                    process.stdin.flush()
                process.stdin.close()
                while (chunk := receive("completion")) is not None:
                    pending += chunk
                self.output(pending.decode("utf-8", errors="replace"))
                code = process.wait(timeout=max(0.1, deadline - time.monotonic()))
                self.trace(f"exit {code}")
                if code != 0:
                    raise AssertionError(f"{shlex.join(args)} failed")
            finally:
                if process.poll() is None:
                    process.kill()
                reader.join(timeout=5)

    def run_case(self, name, execute, *args):
        self.step = 0
        grouped = os.environ.get("GITHUB_ACTIONS") == "true"
        if grouped:
            print(f"::group::{name}", flush=True)
        with (self.logs / f"{name}.log").open("w", encoding="utf-8") as log:
            self.log = log
            self.trace(f"case {name}")
            success = False
            try:
                if name != "initialize":
                    self.workspace = self.root / name
                    shutil.copytree(self.template, self.workspace)
                execute(*args)
                success = True
                self.trace("PASS")
            except Exception as error:
                self.trace(f"FAIL: {error}")
                self.output(traceback.format_exc())
            finally:
                self.results.append((name, success))
                if grouped:
                    print("::endgroup::", flush=True)
        return success

    def initialize(self):
        self.template.mkdir()
        self.interactive(
            ["init"],
            [
                ("What is the repository root branch?", "dev"),
                ("Enter a number between 1 and 4:", "1"),
                ("Domain name", "user"),
                ("Owned paths", "users/**"),
                ("Create another domain?", "y"),
                ("Domain name", "anti-user"),
                ("Owned paths", "anti-user/**"),
                ("Create another domain?", "y"),
                ("Domain name", "finance"),
                ("Owned paths", "finance/**"),
                ("Create another domain?", "n"),
                ("Require feature branches to merge through their domain branch?", "y"),
                ("Enter a number between 1 and 2:", "1"),
                ("Proceed?", "y"),
            ],
        )
        self.git("config", "user.name", "Playground Tester")
        self.git("config", "user.email", "playground@example.test")
        self.check("initial commit count", self.git("rev-list", "--count", "HEAD"), "1")
        self.check("initial tree", self.git("ls-tree", "-r", "--name-only", "HEAD"), "")

    def seed(self, name):
        target = self.workspace / name
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(FIXTURES / name, target)
        self.trace(f"copy fixture {name}")

    def append(self, name, line):
        with (self.workspace / name).open("a", encoding="utf-8") as stream:
            stream.write(f"\n{line}\n")
        self.trace(f"edit {name}: {line}")

    def ref(self, name):
        result = self.git("branch", "--list", f"sg-{name}-??????????", "--format=%(refname)")
        self.check(f"managed refs for {name}", len(result.splitlines()), 1)
        return result

    def tip(self, name):
        return self.git("rev-parse", self.ref(name))

    def files(self, name):
        return self.git("ls-tree", "-r", "--name-only", self.ref(name)).splitlines()

    def reflection(self, domain, name):
        self.sg("checkout", domain)
        self.sg("reflection", "create", "--name", name, "--description", f"Exercise {name}")
        self.sg("checkout", name)

    def lineage(self):
        self.reflection("user", "sign-in")
        self.reflection("sign-in", "jwt")
        self.seed("users/login.txt")
        self.sg("commit", "-m", "Add sign-in specification")
        record = json.loads(self.sg("reflection", "show", "--lineage", "--output", "json", "jwt"))
        self.check("reflection parent", record["parent"], "sign-in")
        self.sg("reflection", "consolidate")
        self.check("first parent tree", self.files("sign-in"), ["users/login.txt"])
        self.check("domain tree before consolidation", self.files("user"), [])
        self.sg("checkout", "sign-in")
        self.sg("reflection", "consolidate")
        self.check("domain tree", self.files("user"), ["users/login.txt"])

    def snapshots(self):
        self.sg("checkout", "user")
        self.seed("users/profile.txt")
        self.seed("finance/payroll.txt")
        self.append("users/profile.txt", "Users context draft")
        self.sg("checkout", "finance")
        self.check("finance folder carried", (self.workspace / "finance/payroll.txt").exists(), True)
        self.append("users/profile.txt", "Finance context edit")
        for context, expected in [("user", "Users context draft"), ("finance", "Finance context edit")]:
            self.sg("checkout", context)
            lines = (self.workspace / "users/profile.txt").read_text(encoding="utf-8").splitlines()
            self.check(f"{context} restored draft", lines[-1], expected)
            self.check(f"{context} committed files", self.files(context), [])
        refs = self.git("for-each-ref", "--format=%(objecttype)", "refs/singularity/snapshots/")
        self.check("private snapshot object types", refs.splitlines(), ["tree", "tree"])

    def workspace_reset(self):
        login, profile, preferences = "users/login.txt", "users/profile.txt", "users/preferences.txt"
        baseline = (FIXTURES / login).read_text(encoding="utf-8")
        parent_file = (FIXTURES / preferences).read_text(encoding="utf-8")

        def read(name):
            return (self.workspace / name).read_text(encoding="utf-8")

        def write(name, text):
            path = self.workspace / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(text, encoding="utf-8")
            self.trace(f"write {name}")

        def remove(name):
            (self.workspace / name).unlink()
            self.trace(f"remove {name}")

        def includes(description, output, *markers):
            self.check(description, [marker for marker in markers if marker in output], list(markers))

        self.reflection("user", "reset-baseline")
        self.seed(login)
        self.seed(profile)
        self.sg("commit", "-m", "Seed tracked workspace files")
        self.sg("reflection", "consolidate")
        self.sg("checkout", "user")
        self.sg("reflection", "create", "--name", "reset-draft", "--description", "Test workspace recovery")
        self.reflection("user", "advance-parent")
        self.seed(preferences)
        self.sg("commit", "-m", "Add parent-only preferences")
        self.sg("reflection", "consolidate")
        self.sg("checkout", "reset-draft")

        write(".singularity/repo/.git/info/exclude", "ignored.txt\n")
        self.append(login, "Reflection-only login edit")
        self.append(preferences, "Carried preferences edit")
        remove(profile)
        write("scratch.txt", "Untracked scratch\n")
        write("ignored.txt", "Ignored local note\n")
        refs = ("for-each-ref", "--format=%(refname) %(objectname)", "refs/heads/")
        branches = self.git(*refs)
        head = self.git("symbolic-ref", "HEAD")

        status = self.sg("workspace", "status")
        includes("status lists all change types", status, "Modified", "Deleted", "Untracked", login, profile, preferences, "scratch.txt")
        self.check("status omits ignored files", "ignored.txt" in status, False)
        diff = self.sg("workspace", "diff", "--parent")
        includes("parent diff shows the carried edit", diff, f"diff --git a/{preferences}", "+Carried preferences edit")

        preview = self.sg("workspace", "reset", "--untracked")
        includes("untracked preview lists affected paths", preview, "Preview only", preferences, "scratch.txt")
        self.check("preview keeps the scratch file", read("scratch.txt"), "Untracked scratch\n")
        self.check("preview keeps the carried edit", read(preferences).splitlines()[-1], "Carried preferences edit")
        self.sg("workspace", "reset", "--untracked", "--apply")
        self.check("parent version restored", read(preferences), parent_file)
        self.check("scratch file removed", (self.workspace / "scratch.txt").exists(), False)
        self.check("tracked edit preserved", read(login).splitlines()[-1], "Reflection-only login edit")
        self.check("tracked deletion preserved", (self.workspace / profile).exists(), False)

        includes("recovery can be previewed", self.sg("workspace", "restore"), "Preview only", "scratch.txt")
        self.sg("workspace", "restore", "--apply")
        self.check("snapshot recovered scratch file", read("scratch.txt"), "Untracked scratch\n")
        self.check("snapshot recovered carried edit", read(preferences).splitlines()[-1], "Carried preferences edit")

        includes("tracked reset can be previewed", self.sg("workspace", "reset", "--tracked"), "Preview only", login, profile)
        self.check("tracked preview keeps the edit", read(login).splitlines()[-1], "Reflection-only login edit")
        self.sg("workspace", "reset", "--tracked", "--apply")
        self.check("tracked baseline restored", read(login), baseline)
        self.check("deleted tracked file restored", read(profile), (FIXTURES / profile).read_text(encoding="utf-8"))
        self.check("untracked scratch survives tracked reset", read("scratch.txt"), "Untracked scratch\n")
        self.check("untracked edit survives tracked reset", read(preferences).splitlines()[-1], "Carried preferences edit")
        self.check("ignored note survived both resets and restore", read("ignored.txt"), "Ignored local note\n")

        remove(profile)
        collision = f"{profile}/local.txt"
        write(collision, "Local directory contents\n")
        self.sg("workspace", "reset", "--tracked", "--apply", expected_error="workspace path")
        self.check("file/directory collision preserves local data", read(collision), "Local directory contents\n")
        self.check("workspace operations kept branch tips", self.git(*refs), branches)
        self.check("workspace operations kept the active context", self.git("symbolic-ref", "HEAD"), head)

    def proposal(self, domain):
        records = json.loads(self.sg("handoff", "list", "--target", domain, "--output", "json"))
        self.check("handoff count", len(records), 1)
        record = records[0]
        self.trace(f"handoff {record['id']} for {record['source_commit']}")
        return record

    def cross_domain(self, mode, decision):
        split = mode == "split"
        parent, name = ("anti-user", "abuse-review") if split else ("user", "sign-in")
        owned, foreign = ("anti-user/review.txt", "users/profile.txt") if split else ("users/login.txt", "finance/report.txt")
        receiving = "user" if split else "finance"
        self.reflection(parent, name)
        self.seed(owned)
        self.seed(foreign)
        self.sg("commit", "-m", "Record a cross-domain change")
        initial = self.tip(parent)
        consolidate = ("reflection", "consolidate", "--handoff-mode", mode)
        self.sg(*consolidate, expected_error=None if split else "consolidation blocked")
        before_decision = self.tip(parent)
        self.check("first consolidation advanced parent", before_decision != initial, split)
        self.check("parent files awaiting approval", self.files(parent), [owned] if split else [])
        record = self.proposal(receiving)
        handoff = record["id"]
        if mode == "wait" and decision == "approve":
            self.sg("handoff", "reason", handoff, "The report is needed for sign-in reporting")
            self.interactive(
                ["handoff", "review", handoff],
                [("Reviewer", "Playground Reviewer"), ("Review notes", "Finance ownership confirmed.")],
            )
            self.check("review keeps status pending", self.proposal(receiving)["status"], "Pending")
            self.sg("handoff", "approve", handoff, "--reason", "Source context test", expected_error="must be decided in context")
            self.reflection(receiving, "finance-review")
            self.sg("handoff", "approve", handoff, "--reason", "Child context test", expected_error="must be decided in context")
        self.sg("checkout", record["resolution_context"])
        self.sg("handoff", decision, handoff, "--reason", "Playground ownership decision")
        self.check("decision leaves parent tip intact", self.tip(parent), before_decision)
        self.sg("checkout", name)
        expected_error = "consolidation rejected" if not split and decision == "reject" else None
        self.sg(*consolidate, expected_error=expected_error)
        expected_files = sorted([owned, foreign]) if decision == "approve" else ([owned] if split else [])
        self.check("parent files after decision", self.files(parent), expected_files)
        if decision == "reject":
            self.check("rejected work left parent tip intact", self.tip(parent), before_decision)
        if split:
            final = self.tip(parent)
            self.sg(*consolidate)
            self.check("split retry leaves parent tip intact", self.tip(parent), final)
            self.check("split retry reuses proposal", self.proposal(receiving)["id"], handoff)

    def delegated(self):
        policy = self.workspace / ".singularity/policy.yaml"
        source = policy.read_text(encoding="utf-8")
        marker = "            - finance/**"
        self.check("finance policy occurrence to edit", source.count(marker), 1)
        policy.write_text(source.replace(marker, marker + "\n        handoff_resolution_context: dev"), encoding="utf-8")
        self.trace("delegate finance decisions to dev in the lab policy")
        self.reflection("user", "contact-review")
        self.seed("finance/personal-details.txt")
        self.sg("commit", "-m", "Document a sample finance contact")
        self.sg("reflection", "consolidate", expected_error="consolidation blocked")
        request = self.proposal("finance")
        self.check("delegated decision context", request["resolution_context"], "dev")
        self.sg("checkout", "finance")
        self.sg("handoff", "approve", request["id"], "--reason", "Wrong context", expected_error="must be decided in context")
        self.sg("checkout", "dev")
        self.sg("handoff", "approve", request["id"], "--reason", "Approved in dev")
        self.sg("checkout", "contact-review")
        self.sg("reflection", "consolidate")
        self.check("delegated approval applied", self.files("user"), ["finance/personal-details.txt"])

    def ownership_failure(self, overlap=False):
        name, expected = "unowned/notes.txt", "no owning domain"
        if overlap:
            policy = self.workspace / ".singularity/policy.yaml"
            source = policy.read_text(encoding="utf-8")
            self.check("anti-user path to replace", source.count("- anti-user/**"), 1)
            policy.write_text(source.replace("- anti-user/**", "- users/**"), encoding="utf-8")
            self.trace("assign users/** to two domains in the lab policy")
            name, expected = "users/login.txt", "matches multiple domains"
        self.reflection("user", "boundary-check")
        self.seed(name)
        self.sg("commit", "-m", "Record a path with an ownership error")
        self.sg("reflection", "consolidate", expected_error=expected)
        self.check("parent remains unchanged", self.files("user"), [])
        self.check("no handoff created", json.loads(self.sg("handoff", "list", "--output", "json")), [])

    def lifecycle(self):
        self.sg("checkout", "user")
        self.sg("reflection", "create", "--name", "draft", expected_error="description is required")
        self.sg("reflection", "create", "--name", "draft", "--description", "Check reflection lifecycle")
        self.sg("checkout", "draft")
        delete = ("reflection", "delete", "--force", "--reason", "Remove the playground reflection", "draft")
        self.sg(*delete, expected_error="active reflection")
        self.sg("checkout", "user")
        self.sg("reflection", "archive", "--reason", "Exercise finished", "draft")
        self.sg("checkout", "draft", expected_error="Archived")
        self.sg(*delete)
        self.check("reflection removed", json.loads(self.sg("reflection", "list", "--output", "json")), [])

    def summary(self):
        lines = ["## Singularity CLI playground", "", "| Case | Result | Trace |", "| --- | --- | --- |"]
        for name, success in self.results:
            lines.append(f"| {name} | {'PASS' if success else 'FAIL'} | `{name}.log` |")
        (self.logs / "summary.md").write_text("\n".join(lines) + "\n", encoding="utf-8")


def main():
    sys.stdout.reconfigure(encoding="utf-8", errors="backslashreplace")
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--logs", type=Path, required=True)
    args = parser.parse_args()
    logs = args.logs.resolve()
    logs.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="singularity-playground-") as scratch:
        lab = Lab(args.binary.resolve(), Path(scratch), logs)
        if lab.run_case("initialize", lab.initialize):
            lab.run_case("lineage", lab.lineage)
            lab.run_case("snapshots", lab.snapshots)
            lab.run_case("workspace-reset", lab.workspace_reset)
            for mode in ("wait", "split"):
                for decision in ("approve", "reject"):
                    lab.run_case(f"{mode}-{decision}", lab.cross_domain, mode, decision)
            lab.run_case("delegated", lab.delegated)
            lab.run_case("unowned", lab.ownership_failure)
            lab.run_case("overlap", lab.ownership_failure, True)
            lab.run_case("lifecycle", lab.lifecycle)
        lab.summary()
    return 0 if all(success for _, success in lab.results) else 1


if __name__ == "__main__":
    raise SystemExit(main())
