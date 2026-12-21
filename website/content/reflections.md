# Reflections

A reflection is a named branch for one task. Its parent determines where completed work goes, and its domain determines which paths you own.

## Create a reflection

Starting from `main`, choose a domain explicitly. The shortcut uses the task name as its description unless you supply one.

```bash
singularity start password-reset --domain users --description "Send reset links"
singularity reflection context
```

For finer control, use the full command. This alternative creates the reflection first and enters it separately. Choose one of the two examples to avoid creating the same name twice.

```bash
singularity reflection create --name password-reset --domain users --description "Send reset links" --priority high --scope auth --scope email
singularity checkout password-reset
```

Priorities are `low`, `normal`, `high` and `critical`. A scope describes the task and can be repeated. It does not extend the domain’s owned paths.

## Work on a child task

While `password-reset` is active, start a smaller task. It inherits the `users` domain and starts from the parent’s committed tip.

```bash
singularity start token-expiry
singularity reflection show --lineage token-expiry
```

The chain now runs from `users` to `password-reset` to `token-expiry`. Finish the child, switch to `password-reset`, then finish the parent to move both changes into `users`. Each consolidation moves one level.

## Find and inspect work

```bash
singularity reflection list --domain users --status active
singularity reflection list --scope auth --search reset --output json
singularity reflection show --lineage --snapshot --handoffs password-reset
```

Use a name or reflection ID with `show` and `checkout`. Run `singularity reflection context` without an argument to print the active reflection. At the root or domain level, use `singularity status`.

## Retire a task

After consolidating, switch to the parent before archiving. Archive keeps the managed branch and its lineage.

```bash
singularity switch password-reset
singularity reflection archive --reason "Expiry checks complete" token-expiry
```

Pending or approved handoffs block normal archival. Resolve them first. Forced archival bypasses that check. Permanent deletion requires `--force` and a nonempty `--reason`, and refuses the active task, a task with children or a task with outstanding handoffs. See [CLI reference](/docs/commands/#reflection-commands).
