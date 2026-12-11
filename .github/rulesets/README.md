# Rulesets

The rules GitHub enforces on this repository's branches, kept here so a change to them can be reviewed. A file here does nothing by itself: an admin applies it under **Settings > Rules > Rulesets > New ruleset > Import a ruleset**, and edits the live ruleset to match whenever the file changes.

A branch pushed to this repository can carry its own workflows, and those run with the repository's secrets. Without this rule write access alone is enough for that, and write access is held by more accounts than the team, service accounts from elsewhere in the organisation among them. Everyone not listed below works from a fork, where a pull request gets no secrets.

JSON cannot hold comments, so each `actor_id` in the file is explained here, in the same order as the file.

## restrict-new-branches-to-team+dependabot

Only the team and Dependabot can create a branch here, push to one or delete one. It covers every branch but `main`, where the organisation's own rule already requires a pull request approved by a code owner. Including `main` would make every merge a rule bypass.

| `actor_type` | `actor_id` | Who | Why |
| --- | --- | --- | --- |
| `Team` | 3087073 | the `terraform-azure` team | the maintainers |
| `Integration` | 29110 | the Dependabot app | opens dependency update PRs |

GitHub does not let the GitHub Actions app be listed, so a workflow's own token cannot push a branch here. The contributor docs are published to GitHub Pages as an upload for that reason, not from a branch.

The team's service account, `hc-github-team-tf-azure`, is not listed, because nothing it runs pushes a branch here any more. If that changes, give it a second ruleset covering only the branch names it needs, and exclude those names from this one.

## Changing it

To look an ID up: `gh api orgs/hashicorp/teams/terraform-azure --jq .id` for a team, `gh api apps/dependabot --jq .id` for an app, `gh api users/hc-github-team-tf-azure --jq .id` for an account.

Any other account that pushes here from a workflow needs listing the same way before this is switched on, or it stops working.
