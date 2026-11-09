# feedback-fixer-fixture

A small CRM codebase used as the target repository when running
[user-feedback-fixer](https://github.com/boldtrail/nexus-core/tree/main/pipelines/app/user-feedback-fixer)
locally. The worker files issues, triage comments and fix pull requests here
instead of in boldtrail/nexus-core.

Layout mirrors nexus-core: a root `go.work` and no root `go.mod`.

| Module | What it does |
|---|---|
| `contacts/` | Contact model, tag filtering, phone normalization |
| `exports/` | CSV export for the export page; ZIP code to city/state lookup |

Run the tests per module:

```sh
(cd contacts && go test ./...)
(cd exports && go test ./...)
```

## Manual Feedback Fixer test

The approval-bound execution and publication workflows are installed on `main`.
Their trusted runtime bundle is pinned in `.github/feedback-fixer-tooling.json`;
neither workflow runs automatically when feedback is submitted.

From the Nexus `feature/feedback-plan-lifecycle` worktree's `pipelines/` directory:

```sh
make send-feedback-flag-local FLAG=bug-csv-missing-contact
```

Follow the issue link in the local worker log. Wait for its proposed plan, then
post `/iterate <your requested change>` as a standalone comment. Wait for the
superseding plan before posting a standalone `/approve`. Approval should produce
one isolated fix run and one PR marked `[AI-GENERATED]` with a red GitHub `CAUTION`
banner requiring human review; this repository's ordinary CI then
runs. Nothing automatically merges, closes the issue, or deploys.

Plan verification and reproduction entries are raw executable commands, such as
`cd exports && go test ./...`; invalid/manual checks fail before coding-model
execution. A historical prose-based plan needs `/iterate` and fresh approval,
not an edit to the approved plan or a rerun of the unchanged failed workflow.

New recovery checkpoints and workflow notices show readable, authenticated status
and plan/run/PR links. They record lifecycle transitions, not extra fix attempts.
Older marker-only comments can display “No description provided”; leave those
signed records untouched, including avoiding GitHub's minimize action, because
their edit timestamps are part of restart validation.

The local worker is explicitly pinned to this repository. Keep the older Tilt
checkout stopped while using this manually prepared worker; it would overwrite
the deployment configuration. The two fixture-only GitHub tokens expire on
2026-11-15. The executor uses the existing local development model key and budget;
no publishing token or model key is injected into generated-code containers.

## PR warning presentation preview

This draft branch exists only to preview the Feedback Fixer PR title and caution
banner. It is not a verified bug fix and must not be merged.
