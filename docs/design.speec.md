You are designing the terminal user interface for Singularity.

Singularity is not a traditional CLI. It is a repository governance system built on top of Git. The UI should feel like a governance console, a dossier viewer, or a document terminal rather than a stream of shell output.

## Core Principle

Every command renders a structured document.

Avoid outputs that look like logs:

Checking policies...
Applying changes...
Success.

Prefer outputs that feel like records:

┌─ reflection ───────────────────────────────────────┐
│ │
│ id auth │
│ status active │
│ │
└────────────────────────────────────────────────────┘

Users should feel as if they are opening governance records, reviewing lineage, inspecting ownership boundaries, or reading operational documents.

The terminal should never resemble build logs, debugging output, or CI pipelines unless explicitly requested.

---

## Visual Identity

The interface should evoke:

- governance records
- project dossiers
- technical documentation
- system terminals
- structured reports

The interface should not evoke:

- Git output
- Linux administration tools
- CI/CD logs
- package managers
- compiler output

---

## Typography

Primary font:

- Berkeley Mono

Fallback fonts:

- JetBrains Mono
- IBM Plex Mono
- SFMono-Regular
- Menlo
- Consolas

Use a dense, terminal-oriented layout with strong alignment and predictable spacing.
Font selection is controlled by the user's terminal emulator.

---

## Layout Structure

All command outputs should follow a document structure:

Header
Metadata
Content Sections
Footer

Example:

┌─ reflection ───────────────────────────────────────┐
│ │
│ name user-auth │
│ status active │
│ │
├─ description ──────────────────────────────────────┤
│ │
│ Handles user authentication and JWT issuance. │
│ │
└────────────────────────────────────────────────────┘

Outputs should be visually framed using box-drawing characters.

Every section should have a clear title and boundary.

Human-readable help and errors use the same document frame. Narrow terminals
wrap content and use a plain layout when the frame would leave too little room.
JSON and YAML output use their native formats.

---

## Color System

Primary Text:

- neutral-100

Secondary Text:

- neutral-300

Muted Text:

- neutral-500

Borders:

- neutral-700 or neutral-800

Primary Accent:

- amber-400 (#fbbf24)

The amber accent should indicate:

- current selection
- active status
- prompts
- focused items
- current operation

Green should indicate success.

Yellow should indicate warnings or pending review.

Red should indicate errors or rejection.

---

## Component Patterns

### Metadata Record

Used for describing objects.

Example:

id auth
status active
domain users

Metadata should be aligned into columns.

---

### Description Section

Descriptions are mandatory where applicable.

Descriptions explain:

- purpose
- responsibility
- intent

Every reflection should clearly communicate why it exists.

Example:

Responsible for user authentication and authorization workflows.

---

### Tree View

Used for lineage and hierarchy.

Example:

users
├── auth
│ ├── jwt
│ └── sessions
└── profile

Tree views should emphasize ancestry and descendants.

---

### Status Checklist

Used for validations and governance checks.

Example:

[x] policy validation
[x] ownership validation
[ ] approval pending

Checklist items communicate progression toward completion.

---

### Owned Paths

Used for ownership boundaries.

Example:

users/**
users/auth/**
users/profile/\*\*

Display owned paths in their own section. A reflection's scope comes from its
position in the hierarchy, its description, and its owned paths.

### Tags

Display tags such as `signin` and `jwt` in a separate section for
categorization, filtering, and discovery. Tags have no effect on ownership,
lineage, policy inheritance, handoffs, consolidation, or permissions.

---

## Reflection Display Specification

Reflection output should contain:

- Name
- Status
- Domain
- Description
- Owned Paths
- Tags
- Parent Reflection
- Child Reflections
- Lineage Information

Example sections:

reflection
description
owned paths
tags
lineage

Descriptions are mandatory and should explain the purpose of the reflection.

---

## Consolidation Display Specification

Consolidation represents applying accepted work from a reflection to its parent context.

Display:

- source
- target
- verification checks
- result

Verification should be shown using checklists.

---

## Handoff Display Specification

Handoffs represent transferring work between governance contexts.

Display:

- source context
- target context
- reason
- status
- approvals

The emphasis should be on ownership movement rather than technical implementation details.

---

## Footer Convention

Every document should end with a footer.

Example:

├────────────────────────────────────────────────────┤
│ singularity | sheet 1/1 | rev 01 │
└────────────────────────────────────────────────────┘

The footer reinforces the impression that the user is viewing a governed document rather than terminal logs.

---

## Design Goal

The terminal should feel like a repository governance workstation.

Users should feel that they are:

- reviewing ownership
- inspecting lineage
- examining governance records
- managing controlled workflows

rather than executing shell commands.

Every object in Singularity should have a canonical document-style representation.
