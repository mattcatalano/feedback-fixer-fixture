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
