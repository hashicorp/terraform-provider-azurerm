# GitHub Actions Workflows

## Naming

Workflow files are grouped by prefix:

| Prefix | Purpose |
| --- | --- |
| `pr-*` | Pull request automation (triage, labels, housekeeping) |
| `pr-check-*` | Standalone PR checks that cannot live inside `pr-checks-combined.yaml` (special runners or their own path filters) |
| `pr-waiting-response-*` | The `waiting-response` label machinery (see below) |
| `issue-*` | Issue automation |
| `milestone-*` | Milestone automation |
| `changelog-*` | Changelog automation |
| `auto-pr-*` | Bots that open PRs for automated regeneration branches |
| `teamcity-*` | TeamCity (acceptance test infrastructure) configuration and triggers |
| `main-checks.yaml` | Tree-state CI checks re-run on every push to `main`/`release/**` (catches semantic merge conflicts); failures surface as commit checks, no PR machinery |
| `main-provider-tests.yaml` | Provider-level acceptance tests (`./internal/provider`) using Azure OIDC, run on pushes to `main` and on demand, in the `provider-tests` environment (restricted to `main`; Azure trusts that environment, not the repository as a whole). Holds no static Azure credentials and must not gain a `pull_request` trigger: it can obtain an Azure token, so it only ever runs merged code. A failure opens an issue |

`build.yml` and `provider-release.yml` are HashiCorp Common Release Tooling (CRT)
files referenced by external release pipelines — do not rename them.

Prefixes describe what a workflow acts on, not how it is invoked. Five files are
reusable building blocks with no triggers of their own (`workflow_call` only):
`pr-save-artifacts.yaml`, `pr-read-artifacts.yaml`, `pr-comment-failure.yaml`,
`pr-comment-failure-outdated.yaml`, and `issue-remove-label.yaml`.

## The artifact relay pattern (why `pr-save-artifacts.yaml` exists)

Several workflows need to *modify* a PR (e.g. add the `waiting-response` label when
CI fails) — but the workflow that detects the condition is not allowed to do so:

1. **PR checks can't write.** Checks run on `pull_request`, and for PRs from forks
   the `GITHUB_TOKEN` is read-only, because the workflow executes untrusted code.
2. **The privileged side is blind.** Workflows triggered by `workflow_run` execute
   in the base repo with write permissions, but their event payload does not
   reliably identify the PR — `github.event.workflow_run.pull_requests` is empty
   for fork PRs.

So the two halves communicate through an artifact:

```
pull_request workflow (untrusted, read-only, knows the PR)
  └─ on failure: pr-save-artifacts.yaml uploads wr_actions/{ghowner,ghrepo,prnumber}.txt
       └─ workflow_run workflow (trusted, write token, blind)
            └─ downloads the artifact → labels that PR
```

Concretely:

- Every job in `pr-checks-combined.yaml` and every `pr-check-*` workflow calls
  `pr-save-artifacts.yaml` on failure.
- `pr-waiting-response-on-ci-fail.yaml` triggers on those workflows' **display
  names** (`workflow_run` matches names, not filenames), downloads the artifact,
  and adds the `waiting-response` label (used by project boards and the
  stale/close housekeeping chain).
- The same pattern powers the review flow: `pr-reviewed.yaml` uploads the
  reviewer/state artifact, `pr-waiting-response-on-review.yaml` applies it.
- It also powers the labels that follow a PR being opened, edited or pushed to:
  `pr-changed.yaml` uploads the PR number and what happened, and
  `pr-label-size.yaml`, `pr-label-type.yaml`,
  `pr-waiting-response-remove-on-commit.yaml` and
  `teamcity-remove-label-on-commit.yaml` read it through `pr-read-artifacts.yaml`
  and each act on the events they care about.

`pull_request_target` is not used: GitHub blocks it by default in public
repositories. Two things follow from running on `pull_request` instead: a first-time
contributor's PR gets no labels until a maintainer approves its workflow runs, and
a PR with merge conflicts gets none until the conflicts are resolved.

`milestone-link.yaml` needs no relay: it runs on the push to `main` a merge makes
and looks up the PR from the commit.

**When adding a new PR check**: if its failure should mark the PR
`waiting-response`, the check must (a) call `pr-save-artifacts.yaml` on failure
and (b) have its display name added to the `workflow_run` list in
`pr-waiting-response-on-ci-fail.yaml`. One without the other does nothing.

**Security note**: artifact contents come from the untrusted side. Never trust
them for anything more dangerous than labelling — a malicious PR could upload an
arbitrary PR number. `pr-read-artifacts.yaml` only accepts a PR that comes from
the same fork and branch as the run that uploaded the artifact.

## Renaming caveats

- `workflow_run` triggers reference workflow **display names** — renaming a
  workflow's `name:` silently breaks its consumers (`pr-waiting-response-on-ci-fail.yaml`,
  `pr-waiting-response-on-review.yaml`, `pr-assign-reviewer.yaml`, `changelog-update.yaml`,
  and the four consumers of `pr-changed.yaml` listed above).
- Reusable workflows (`pr-save-artifacts.yaml`, `pr-read-artifacts.yaml`, `pr-comment-failure*.yaml`,
  `issue-remove-label.yaml`) are referenced by **file path** in `uses:` lines.
- Several checks have a self-referencing `paths:` trigger that must be updated
  when the file is renamed.
