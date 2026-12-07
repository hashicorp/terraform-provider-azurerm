# Rulesets

The rules GitHub enforces on this repository's branches, kept here so a change to them can be reviewed. A file here does nothing by itself: an admin applies it under **Settings > Rules > Rulesets > New ruleset > Import a ruleset**, and edits the live ruleset to match whenever the file changes.

## restrict-branch-pushes

Only the team and the automation it relies on can create a branch here or push to one. Everyone else works from a fork, where a pull request gets no secrets.

A branch pushed to this repository can carry its own workflows, and those run with the repository's secrets. Without this rule write access alone is enough for that, and write access is held by more accounts than the team, service accounts from elsewhere in the organisation among them.

Who can still push:

| Who | ID | Why |
|---|---|---|
| `terraform-azure` team | 3087073 | the maintainers |
| GitHub Actions | 15368 | publishes the contributor docs to `gh-pages` |
| Dependabot | 29110 | opens dependency update PRs |
| `hashicorp-tsccr` | 312369 | opens PRs pinning actions |

A ruleset can list teams and apps but not single accounts. The service accounts that open the `CHANGELOG.md` and `auto-deps-pr/` PRs and push changelog entries to PR branches need to be in a listed team before this is switched on, or those stop working.
