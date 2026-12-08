# Rulesets

The rules GitHub enforces on this repository's branches, kept here so a change to them can be reviewed. A file here does nothing by itself: an admin applies it under **Settings > Rules > Rulesets > New ruleset > Import a ruleset**, and edits the live ruleset to match whenever the file changes.

A branch pushed to this repository can carry its own workflows, and those run with the repository's secrets. Without these rules write access alone is enough for that, and write access is held by more accounts than the team, service accounts from elsewhere in the organisation among them. Everyone not listed below works from a fork, where a pull request gets no secrets.

JSON cannot hold comments, so each `actor_id` in the files is explained here, in the same order as the file.

## restrict-new-branches-to-team

Only the team and Dependabot can create a branch here, push to one or delete one. It covers every branch but the three kinds the service account uses, which the next ruleset covers.

| `actor_type` | `actor_id` | Who | Why |
|---|---|---|---|
| `Team` | 3087073 | the `terraform-azure` team | the maintainers |
| `Integration` | 29110 | the Dependabot app | opens dependency update PRs |

GitHub does not let the GitHub Actions app be listed, so a workflow's own token cannot push a branch here. The contributor docs are published to GitHub Pages as an upload for that reason, not from a branch.

## restrict-service-account-to-own-branches

The team's service account can create, push and delete the branches its PRs come from, and no others: `automated-changelog`, `auto-deps-pr/updating-go-azure-sdk-to-*` and `auto-pandora-pr/*`.

| `actor_type` | `actor_id` | Who | Why |
|---|---|---|---|
| `Team` | 3087073 | the `terraform-azure` team | the maintainers |
| `User` | 105039713 | `hc-github-team-tf-azure` | the service account behind the `CHANGELOG.md`, go-azure-sdk and Pandora PRs |

## Changing them

To look an ID up: `gh api orgs/hashicorp/teams/terraform-azure --jq .id` for a team, `gh api apps/dependabot --jq .id` for an app, `gh api users/hc-github-team-tf-azure --jq .id` for an account.

Any other account that pushes here from a workflow needs listing the same way before these are switched on, or it stops working.
