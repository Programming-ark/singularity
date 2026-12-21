# Quickstart

Create a disposable workspace, finish a sign-in task, then request a review from a second domain. Run these commands in Bash or Git Bash.

## Initialize a workspace

Start in a new directory so the CLI has a clean set of files to manage. Run each remaining command from this directory.

```bash
mkdir singularity-demo && cd singularity-demo
singularity init
```

Use these answers in the setup wizard. Press Enter to accept each suggested path.

| Prompt | Answer |
| --- | --- |
| Root branch and repository type | `main` and Monolith |
| First domain and owned paths | `users` and `users/**` |
| Create another domain? | Yes |
| Second domain and owned paths | `finance` and `finance/**` |
| Create another domain? | No |
| Require merges through domain branches? | Yes |
| Cross-domain changes | Create Handoff |
| Proceed? | Yes |

You should see a policy file at `.singularity/policy.yaml` and a managed Git repository at `.singularity/repo`. If your Git name and email are already configured, you’re ready to commit. Singularity asks for missing details on your first interactive commit. You can also [set your workspace identity](/docs/installation/#before-your-first-commit) ahead of time.

## Finish your first task

Start from the users domain, create the `sign-in` reflection, then enter it. Add a file owned by `users`.

```bash
singularity checkout users
singularity reflection create --name sign-in --description "Draft sign-in"
singularity checkout sign-in
mkdir -p users
printf 'Sign-in notes\n' > users/sign-in.txt
singularity workspace status
```

Look for `users/sign-in.txt` in the output. Save the file and apply its commit to the parent.

```bash
singularity commit -m "Add sign-in notes"
singularity reflection consolidate
singularity workspace diff --parent
```

The parent now contains the same work. Expect no differences from the parent. Stay on `sign-in` for the next step.

## Request a review

Add a report owned by `finance`. Inspect the proposed change while you are still on `sign-in`.

```bash
mkdir -p finance
printf 'Count sign-ins per month\n' > finance/report.txt
singularity workspace diff --parent
```

Commit the proposal. This time consolidation reports a blocked result and exits with a nonzero status. That result is expected. The report stays on your reflection while it awaits review.

```bash
singularity commit -m "Draft a sign-in report"
singularity reflection consolidate
```

Find the pending request. Copy its ID and substitute it for `HANDOFF_ID` in the next commands.

```bash
singularity handoff list --target finance --status pending
```

## Approve and consolidate

Switch roles in this local exercise. Inspect the committed changes on the source reflection, then enter the finance context and check the request.

```bash
singularity workspace diff --parent
singularity checkout finance
singularity handoff show HANDOFF_ID
```

If the diff matches your report, record an approval with a reason.

```bash
singularity handoff approve HANDOFF_ID --reason "Monthly count verified"
```

Return to the source reflection and apply the waiting change.

```bash
singularity checkout sign-in
singularity reflection consolidate
singularity workspace diff --parent
singularity handoff show HANDOFF_ID
```

The parent diff should be empty. The report landed in the `users` parent. Reviewing it did not move the `finance` branch. The current build marks the request **Completed**. Older versions may still say **Approved**.

## Keep exploring

Try the [shorter daily workflow](/#the-daily-workflow) on a new task. Singularity also includes [numbered recovery points](/docs/recovery/), a [context prompt](/docs/shell/) and [signed reviews](/docs/signed-reviews/) across two computers.
