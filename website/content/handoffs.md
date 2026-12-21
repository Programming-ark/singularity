# Handoffs

A handoff records a request to change paths owned by another domain. It connects a source reflection, a commit range, a destination domain and a decision context.

## Propose a change

With Create Handoff enabled, commit work that touches another domain and run consolidation. The [quickstart](/docs/quickstart/#request-a-review) creates an example using a finance report.

```bash
singularity finish
```

A blocked result means some work is waiting. Singularity creates one request per destination domain for that reflection and commit range. Multiple changed files belonging to the same owner share a request.

## Find the request

```bash
singularity inbox
singularity handoff list --source users --target finance --status pending
```

The inbox follows the current context. The list searches the full local registry. Copy an ID from the output and replace `HANDOFF_ID` in these examples.

```bash
singularity handoff show HANDOFF_ID
singularity handoff diff HANDOFF_ID
```

The record lists the paths routed to that owner. The diff shows the **full commit range**, which can include work for other owners.

## Give the reviewer context

Describe why the other domain needs to change and what a reviewer should check.

```bash
singularity handoff reason HANDOFF_ID "Verify the monthly reporting interval"
```

You can revise the reason later. Source, destination, commits and affected paths come from consolidation. To send the proposal to another workspace, use [signed reviews](/docs/signed-reviews/).

## Follow the lifecycle

| State | What to do next |
| --- | --- |
| Pending | [Review the proposal](/docs/reviews/) in its recorded context or cancel it if superseded. |
| Approved | Return to the source and consolidate once all required requests are approved. |
| Rejected | Read the rationale. Address it in a revised commit range before requesting review again. |
| Completed | The reviewed work has been applied to the parent. Archive the record if desired. |
| Cancelled | The request has been withdrawn. Its record can be archived. |
| Archived | Use `handoff show` to read the retained history. |

Re-running the same range reuses the same ID. Cancelling or archiving a record does not turn it into an approval.
