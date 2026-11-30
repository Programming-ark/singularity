# Singularity CLI playground

Use this guide to exercise the actual CLI in scratch workspaces. Each case
starts from a copy of the same initialized template. The sample files stay
outside those workspaces until a case copies them in, because
`singularity commit` captures tracked changes and non-ignored new files.

## Automated run and traces

The **CLI Playground** GitHub Actions workflow builds Singularity and runs
the cases below against that binary. The driver answers the real init and
handoff review prompts using the CLI's accessible terminal mode. It uses
native Git commands to check the resulting refs and trees.

Each case has its own log with UTC timestamps, numbered commands, prompt
answers, command output, exit codes, and expected versus actual results.
The Actions run summary lists the cases and their trace files. Download the
`playground-<run-id>-<attempt>` artifact for the full traces and `build.log`,
including when a case fails.

To run locally from Bash or Git Bash, build the binary as shown below, then
run the driver from the source repository before changing to the manual
template directory:

```bash
python3 playground/run.py --binary "$BIN" --logs "$LAB_ROOT/logs"
```

Use `python` instead of `python3` if that is the launcher on your system.

## Build and initialize the template

Run these commands in Bash or Git Bash from the Singularity source repository.

```bash
SOURCE_ROOT=$(pwd -P)
FIXTURES="$SOURCE_ROOT/playground/fixtures"
LAB_ROOT=$(mktemp -d)
BIN="$LAB_ROOT/singularity"
if [ "$(go env GOOS)" = windows ]; then BIN="$BIN.exe"; fi
go build -o "$BIN" .
singularity() { "$BIN" "$@"; }
mkdir "$LAB_ROOT/template"
cd "$LAB_ROOT/template"
singularity init
```

Answer the wizard prompts as follows. In a selectable list, choose the named
option. Numbered prompts accept the corresponding number. Enter the owned
paths below exactly, including `/**`.

| Prompt | Answer |
| --- | --- |
| Repository root branch | `dev` |
| Repository type | **Monolith** |
| First domain and owned paths | `user`, `users/**` |
| Create another domain? | **Yes** |
| Second domain and owned paths | `anti-user`, `anti-user/**` |
| Create another domain? | **Yes** |
| Third domain and owned paths | `finance`, `finance/**` |
| Create another domain? | **No** |
| Require feature branches to merge through their domain branch? | **Yes** |
| Cross-domain strategy | **Create Handoff** |
| Proceed? | **Yes** |

Set a Git identity in the template's managed repository. This stays local to
the lab and supplies author information for `singularity commit`.

```bash
git -C .singularity/repo config user.name 'Playground Tester'
git -C .singularity/repo config user.email 'playground@example.test'
git -C .singularity/repo log -1 --oneline
git -C .singularity/repo ls-tree -r --name-only HEAD
```

Expect one initial commit and an empty tree. The following helpers create
fresh cases and inspect managed refs without changing them.

```bash
new_case() {
  local destination
  destination=$(mktemp -d "$LAB_ROOT/$1.XXXXXX") || return
  cp -R "$LAB_ROOT/template/." "$destination" || return
  cd "$destination" || return
}
ref() { git -C .singularity/repo branch --list "sg-$1-??????????" --format='%(refname)'; }
tip() { git -C .singularity/repo rev-parse "$(ref "$1")"; }
files() { git -C .singularity/repo ls-tree -r --name-only "$(ref "$1")"; }
```

## 1. In-domain work and reflection lineage

```bash
new_case lineage
singularity checkout user
singularity reflection create --name sign-in --description 'Implement user sign-in' --scope signin
singularity checkout sign-in
singularity reflection create --name jwt --description 'Document token handling'
singularity checkout jwt
mkdir -p users
cp "$FIXTURES/users/login.txt" users/
singularity commit -m 'Add sign-in specification'
singularity reflection show --lineage jwt
singularity reflection consolidate
files sign-in
files user
```

`jwt` has `sign-in` as its parent, and `sign-in` belongs to `user`. The first
consolidation puts `users/login.txt` in `sign-in` while `user` remains empty.
Finish moving the work up one more step:

```bash
singularity checkout sign-in
singularity reflection consolidate
files user
singularity reflection list --domain user --output json
```

## 2. Workspace snapshots and carried folders

```bash
new_case snapshots
singularity checkout user
mkdir -p users finance
cp "$FIXTURES/users/profile.txt" users/
cp "$FIXTURES/finance/payroll.txt" finance/
printf '\nUsers context draft\n' >> users/profile.txt
singularity checkout finance
tail -n 1 users/profile.txt
printf '\nFinance context edit\n' >> users/profile.txt
singularity checkout user
tail -n 1 users/profile.txt
singularity checkout finance
tail -n 1 users/profile.txt
git -C .singularity/repo for-each-ref --format='%(refname) %(objecttype)' refs/singularity/snapshots/
files user
files finance
```

The two folders carry into the new context. Returning to each context restores
its own saved edit for the shared path. Git shows private snapshot refs of type
`tree`; both committed branch trees remain empty.

## 3. Inspect, reset, and recover a workspace

Create a reflection before its parent gains `users/preferences.txt`. That
makes the preferences file tracked on the parent and untracked when it carries
into the older reflection.

```bash
new_case workspace-reset
singularity checkout user
singularity reflection create --name reset-baseline --description 'Seed tracked workspace files'
singularity checkout reset-baseline
mkdir -p users
cp "$FIXTURES/users/login.txt" "$FIXTURES/users/profile.txt" users/
singularity commit -m 'Seed tracked workspace files'
singularity reflection consolidate
singularity checkout user
singularity reflection create --name reset-draft --description 'Test workspace recovery'
singularity reflection create --name advance-parent --description 'Add a parent-only preference file'
singularity checkout advance-parent
cp "$FIXTURES/users/preferences.txt" users/
singularity commit -m 'Add parent-only preferences'
singularity reflection consolidate
singularity checkout reset-draft
```

Make these changes in the visible workspace. The ignore rule lives in the
managed Git repository, so it applies without adding a governance path for a
top-level `.gitignore`.

```bash
mkdir -p .singularity/repo/.git/info
printf 'ignored.txt\n' >> .singularity/repo/.git/info/exclude
printf '\nReflection-only login edit\n' >> users/login.txt
printf '\nCarried preferences edit\n' >> users/preferences.txt
rm users/profile.txt
printf 'Untracked scratch\n' > scratch.txt
printf 'Ignored local note\n' > ignored.txt
before=$(tip reset-draft)
context=$(git -C .singularity/repo symbolic-ref HEAD)
singularity workspace status
singularity workspace diff --parent
```

Status shows a modified login file, a deleted profile, and two untracked
files. The parent diff includes the carried preferences edit. The ignored
note stays out of both views.

```bash
singularity workspace reset --untracked
test -f scratch.txt
tail -n 1 users/preferences.txt
singularity workspace reset --untracked --apply
test ! -e scratch.txt
git diff --no-index --ignore-cr-at-eol -- users/preferences.txt "$FIXTURES/users/preferences.txt"
tail -n 1 users/login.txt
test ! -e users/profile.txt
```

Preview leaves all files in place. Applying the untracked reset removes the
scratch file and restores the parent version of preferences. The login edit
and tracked profile deletion remain.

```bash
singularity workspace restore
test ! -e scratch.txt
singularity workspace restore --apply
cat scratch.txt
tail -n 1 users/preferences.txt
singularity workspace reset --tracked
singularity workspace reset --tracked --apply
git diff --no-index --ignore-cr-at-eol -- users/login.txt "$FIXTURES/users/login.txt"
git diff --no-index --ignore-cr-at-eol -- users/profile.txt "$FIXTURES/users/profile.txt"
tail -n 1 users/preferences.txt
cat scratch.txt ignored.txt
```

Recovery restores the scratch file and preferences edit. The tracked reset
restores the committed login and profile files, while preserving those
untracked edits and the ignored note.

```bash
rm users/profile.txt
mkdir users/profile.txt
printf 'Local directory contents\n' > users/profile.txt/local.txt
singularity workspace reset --tracked --apply
cat users/profile.txt/local.txt
test "$(tip reset-draft)" = "$before"
test "$(git -C .singularity/repo symbolic-ref HEAD)" = "$context"
```

The last reset refuses to overwrite an untracked directory. Its contents,
the reflection tip, and the active context stay in place.

## 4. Wait mode and approval in the receiving context

```bash
new_case wait-approve
singularity checkout user
singularity reflection create --name sign-in --description 'Add sign-in and finance reporting notes'
singularity checkout sign-in
mkdir -p users finance
cp "$FIXTURES/users/login.txt" users/
cp "$FIXTURES/finance/report.txt" finance/
singularity commit -m 'Add sign-in and reporting notes'
before=$(tip user)
singularity reflection consolidate --handoff-mode wait
test "$(tip user)" = "$before"
singularity handoff list --target finance
```

Consolidation reports **blocked** and exits nonzero. Copy the handoff ID from
the list and paste it at the prompt. The first approval attempt below should
fail because the active context is still `sign-in`. Adding notes is allowed.

```bash
read -r -p 'Handoff ID: ' handoff_id
singularity handoff show "$handoff_id"
singularity handoff reason "$handoff_id" "The report is needed for sign-in reporting"
singularity handoff review "$handoff_id"
singularity handoff approve "$handoff_id" --reason 'Wrong context test'
singularity checkout finance
singularity reflection create --name finance-review --description 'Check child context permissions'
singularity checkout finance-review
singularity handoff approve "$handoff_id" --reason 'Child context test'
singularity checkout finance
singularity handoff approve "$handoff_id" --reason 'Finance reviewed the report'
test "$(tip user)" = "$before"
singularity checkout sign-in
singularity reflection consolidate --handoff-mode wait
files user
```

For the interactive review, enter a reviewer name and a short note. Follow
the prompt's submit hint. The approval from `finance-review` also fails. The
final tree must contain both `users/login.txt`
and `finance/report.txt`.

For the rejection variant, repeat in a new case and use
`singularity handoff reject "$handoff_id" --reason "Report needs revision"`
from `finance`. Consolidation from `sign-in` then reports **rejected** and
`test "$(tip user)" = "$before"` still passes.

## 5. Split mode, rejection, and a safe retry

```bash
new_case split-reject
singularity checkout anti-user
singularity reflection create --name abuse-review --description 'Update the abuse review and account profile'
singularity checkout abuse-review
mkdir -p anti-user users
cp "$FIXTURES/anti-user/review.txt" anti-user/
cp "$FIXTURES/users/profile.txt" users/
singularity commit -m 'Update abuse review and account profile'
singularity reflection consolidate --handoff-mode split
partial=$(tip anti-user)
files anti-user
singularity reflection consolidate --handoff-mode split
test "$(tip anti-user)" = "$partial"
singularity handoff list --target user
read -r -p 'Handoff ID: ' handoff_id
singularity checkout user
singularity handoff reject "$handoff_id" --reason 'Profile changes need a separate review'
singularity checkout abuse-review
singularity reflection consolidate --handoff-mode split
test "$(tip anti-user)" = "$partial"
files anti-user
```

The parent contains only `anti-user/review.txt`. Repeating the split creates no
extra parent commit. To exercise approval instead, rerun this case in a new
workspace and replace `reject` with `approve`. The final consolidation then
adds `users/profile.txt`.

## 6. Delegated handoff decision

Run `new_case delegate`, then open `.singularity/policy.yaml` in your editor.
Add `handoff_resolution_context: dev` inside the `finance` entry at the same
indentation level as `paths`. Create the proposal after saving that policy.

```bash
singularity checkout user
singularity reflection create --name contact-review --description 'Review fictional payroll contacts'
singularity checkout contact-review
mkdir -p finance
cp "$FIXTURES/finance/personal-details.txt" finance/
singularity commit -m 'Document the sample payroll contact'
singularity reflection consolidate --handoff-mode wait
singularity handoff list --target finance
read -r -p 'Handoff ID: ' handoff_id
singularity handoff show "$handoff_id"
singularity checkout finance
singularity handoff approve "$handoff_id" --reason 'Destination context test'
singularity checkout dev
singularity handoff approve "$handoff_id" --reason 'Approved in the delegated context'
singularity checkout contact-review
singularity reflection consolidate --handoff-mode wait
files user
```

The handoff lists `finance` as its target domain and `dev` as its resolution
context. Approval from `finance` fails. After approval from `dev`, the parent
contains `finance/personal-details.txt`.

## 7. Expected failures

### An unowned file

```bash
new_case unowned
singularity checkout user
singularity reflection create --name boundary-check --description 'Check the ownership boundary'
singularity checkout boundary-check
mkdir -p unowned
cp "$FIXTURES/unowned/notes.txt" unowned/
singularity commit -m 'Record an unowned path'
singularity reflection consolidate
files user
```

Consolidation reports that the path has no owning domain and leaves the
parent empty.

### Overlapping ownership

Run `new_case overlap` and change the `anti-user` path in
`.singularity/policy.yaml` from `anti-user/**` to `users/**`. Leave the `user`
path as-is.

```bash
singularity checkout user
singularity reflection create --name overlap --description 'Check ambiguous ownership'
singularity checkout overlap
mkdir -p users
cp "$FIXTURES/users/login.txt" users/
singularity commit -m 'Record a path with multiple owners'
singularity reflection consolidate
singularity handoff list
```

Consolidation reports that the path matches multiple domains. The parent
stays empty and no handoff is proposed.

### Reflection lifecycle

```bash
new_case lifecycle
singularity checkout user
singularity reflection create --name draft
singularity reflection create --name draft --description 'Check reflection lifecycle'
singularity checkout draft
singularity reflection delete --force --reason 'Check active-context protection' draft
singularity checkout user
singularity reflection archive --reason 'Exercise finished' draft
singularity checkout draft
singularity reflection list --status archived
singularity reflection delete --force --reason 'Remove the playground reflection' draft
singularity reflection list --output json
```

Expect errors for the missing description, deleting the active reflection,
and checking out an archived reflection. The final list is empty after
deletion.
