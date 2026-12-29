# Feature specifications

The directories in this folder are split into two kinds of records:

- **Retrospective baseline**: `001`–`005` reconstruct current DMS behavior
  from source, OpenAPI, ADRs, tests, deployment files, and available commit
  history. They are not original prompts, historical specifications, or
  records of the order in which the software was built. Their task checkboxes
  record only what current evidence supports.
- **Future feature SDD**: create the next sequentially numbered directory
  only after the user selects and scopes a feature. Such work uses the normal
  Spec Kit workflow and is a forward-looking proposal until approved.

Feature `006-pluggable-object-storage` is an approved forward-looking feature
whose implementation supersedes the S3-only deployment snapshot in baseline
005. It does not change what the retrospective baseline claimed existed when
it was reconstructed. The next newly scoped feature uses `007`.

Feature `007-local-devcontainer` is an approved forward-looking feature for
the Compose-backed Dev Container workflow and ephemeral kind deployment
validation. It preserves the retrospective baseline and the provider decision
recorded in feature 006 and DMS ADR-0011.

All five baselines describe the repository at their 2026-12-29
reconstruction point. Later approved implementation work does not retroactively
rewrite those observations; add a link or explicit snapshot note where a
baseline's old implementation path or provider statement would otherwise look
current.

The checked-in Spec Kit configuration uses sequential feature numbering.
Retrospective directories deliberately begin with `001` because no existing
feature directories were present when this baseline was reconstructed:

```text
specs/
  001-document-lifecycle-catalog/
  002-binary-version-concurrency/
  003-oidc-shared-access/
  004-retention-pruning/
  005-kubernetes-helm-deployment/
  006-pluggable-object-storage/
  007-local-devcontainer/
    spec.md
    plan.md
    tasks.md
```

For baseline records, `spec.md` describes observed behavior, `plan.md` maps
that behavior to the current architecture, and `tasks.md` records the
evidence-backed implementation inventory and verification limits. Dates in
those files are reconstruction dates only. Story and task labels are
traceability labels, not historical priority or execution order. No original
feature prompts, owners, or sequencing are inferred.

For future features, use `spec.md` for user outcomes and acceptance criteria,
`plan.md` for technical design, and `tasks.md` for implementation work. Include
other artifacts produced by the Spec Kit workflow when useful.

Feature artifacts supplement rather than replace the project constitution and
ADRs. Link the applicable records from
[`docs/architecture-knowledge/adr`](../docs/architecture-knowledge/adr/README.md)
and [`docs/adr`](../docs/adr/README.md); propose a new or superseding ADR when
work needs a durable architecture decision.

Only create a future feature directory after the user has selected and scoped
the work. The enterprise opportunity backlog in `docs/` is discussion input,
not approved scope or requirements; it was not used to create the baseline
directories.
