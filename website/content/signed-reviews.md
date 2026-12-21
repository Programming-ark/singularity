# Signed reviews

Exchange a handoff between two workspaces through Git. The requester publishes a proposal and later verifies the reviewer’s signed decision.

## Prepare both workspaces

Use a common origin, identical policy file bytes, and Git authors configured in both managed repositories. Configure the reviewer’s Git signing key and the requester’s local trust settings before you create a handoff.

For SSH signing, the reviewer sets `gpg.format` to `ssh` and `user.signingkey` to their existing signing key. The requester sets `gpg.ssh.allowedSignersFile` to a trusted local file. Run the appropriate commands on each machine using your own paths.

```bash
# Reviewer
git -C .singularity/repo config gpg.format ssh
git -C .singularity/repo config user.signingkey "$HOME/.ssh/review_key"
```

```bash
# Requester
git -C .singularity/repo config gpg.format ssh
git -C .singularity/repo config gpg.ssh.allowedSignersFile "$HOME/.ssh/allowed_signers"
```

Add the verified signing key fingerprint to `reviewer_keys` under the target domain in both policies. Use the exact fingerprint returned by Git’s `%GF` for that key. See [Reviewer settings](/docs/policy/#reviewer-settings). Local account names and signing fingerprints are separate checks.

## Publish a proposal

As the requester, run `singularity finish` on a cross-domain change. Copy the pending request ID from `singularity inbox` and replace `HANDOFF_ID` below.

> The proposal is unsigned and publishes the entire reachable source history and review metadata to the remote. Confirm who can read that repository, including files outside the target domain.

```bash
singularity handoff publish HANDOFF_ID
```

Give the reviewer the ID. The branch is named `singularity/handoffs/HANDOFF_ID`. Exchange is explicit, so a shell refresh alone will not receive a proposal.

## Receive and inspect

On the reviewer’s machine, list published IDs, import the requested proposal and inspect the full range before deciding.

```bash
singularity handoff remote
singularity handoff receive HANDOFF_ID
singularity handoff show HANDOFF_ID
singularity handoff diff HANDOFF_ID
```

Receiving a proposal checks the source range and routed paths against local ownership rules. It does not check out the source files. Confirm that the proposed work matches what the author intended.

## Send the decision

Switch to the recorded resolution context. For example, if `finance` reviews this change and the report is correct, approve and publish.

```bash
singularity switch finance
singularity handoff approve HANDOFF_ID --reason "Monthly total verified"
singularity handoff publish HANDOFF_ID
```

The publication signs a Git commit that advances the pending proposal branch. Rejection follows the same flow with `handoff reject`. The remote proposal must still match the local request.

## Verify and finish

On the original requester’s machine, receive the response and inspect its decision.

```bash
singularity handoff receive HANDOFF_ID
singularity handoff show HANDOFF_ID
```

Import requires a matching pending request, the same policy revision, a valid Git signature with status `G` and a permitted signer fingerprint. After all approvals, run `singularity finish` in the original reflection. If rejected, revise the work first.

Completion, cancellation and archival remain local. Published branches remain on the remote. Coordinate cleanup with the repository maintainers.
