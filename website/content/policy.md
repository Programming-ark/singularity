# Policy reference

The workspace policy connects logical branches to owned paths, review destinations and reviewer identities. Singularity reads it from .singularity/policy.yaml.

## Repository structure

Use `singularity init` to create both the policy and the corresponding branches. The advanced wizard, `singularity init --advanced`, exposes additional settings. This example illustrates a two-domain policy.

```yaml
root_branch: main
repository_type: monolith
protected: [main]
domains:
  users:
    paths: ["users/**"]
    consolidation_required: true
    direct_merge: false
  finance:
    paths: ["finance/**"]
    consolidation_required: true
    direct_merge: false
cross_domain:
  strategy: handoff
handoff:
  approval_required: true
```

The root branch identifies the upstream source commit used for a clone. Additional protected contexts are created during initialization. Domain names must be distinct from root and protected contexts. The branch name `singularity-config` is reserved for configuration exchange.

## Review routing

Set `cross_domain.strategy` to `handoff` for proposals or `reject_merge` to reject cross-domain consolidation. Neither resolves overlapping or missing path ownership. See [Domains and ownership](/docs/domains/).

By default, `finance` reviews requests targeting its paths. To delegate new requests to `main`, add a resolution context to the existing finance entry.

```yaml
finance:
  paths: ["finance/**"]
  handoff_resolution_context: main
```

That branch must already exist. Check `singularity handoff show HANDOFF_ID` for the context recorded on an existing request. Child reflections do not inherit that decision authority.

## Reviewer settings

Use the following keys inside the target domain’s policy entry. Substitute your own account names and verified key fingerprints.

```yaml
reviewers: ["sam", "lee"]
reviewer_keys: ["SHA256:REPLACE_WITH_SIGNER_FINGERPRINT"]
```

- `reviewers` limits local decisions to exact OS account names. An empty or absent list allows any local account in the designated context.
- `reviewer_keys` lists signing fingerprints permitted for imported decisions. An empty list permits no remote decision. Git must also validate the signature.
- Review note authors are descriptive. They do not grant permission to approve.

The local workspace owner can edit the policy and registry. Use repository permissions and protected branches for controls outside this local workflow.

## Roll out changes

Review policy changes with the team before running `singularity push`. The [configuration snapshot](/docs/remotes/#publish-configuration) replaces the previous branch tip. Existing workspaces need the same policy file bytes, including line endings, for signed review exchange. A new clone starts from the current configuration.

Changing a policy revision can invalidate an existing approval during consolidation. Review and confirm again in the required context. Avoid changing review routes mid-request.

## Alpha limitations

The advanced wizard can store fields for trusted domains, expiration, direct merges and dependency governance. Do not rely on those fields to expire a request, bypass a required approval or automatically promote work to the root. Current consolidation follows the immediate parent and checks approvals for every routed domain.
