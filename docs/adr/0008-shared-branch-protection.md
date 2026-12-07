# ADR 0008: Protect shared branches with rulesets

Status: accepted

## Context

Work flows `feature` → `dev` → `test` → `prod`, and `dev` is the default branch. The repository has a single maintainer, and CI (`check`) runs on every pull request into the three shared branches.

## Decision

- `dev`, `test` and `prod` block deletion and force-pushes, require a pull request, and require the `check` status to pass. Required approvals are 0, so the maintainer can merge their own pull requests.
- Nobody bypasses the rules, the owner included.
- All pull requests into `dev`, `test` and `prod` are merged with a merge commit.
- The rules are repository rulesets, not classic branch protection, because rulesets can restrict the merge method per target branch.
- Branches are not required to be up to date before merging, and history is not required to be linear.

## Consequences

Nothing reaches a shared branch without passing CI, including the maintainer's own work. If CI itself breaks, fix it through a pull request, since the pull request runs its own version of the workflow. A stuck maintainer can edit the ruleset in the repository settings. The ruleset JSON is not stored in the repo, so this ADR is the record of the intent.

Merge commits keep every commit of a feature in the history, grouped under the pull request that brought it in. Promotion merge commits keep `test` and `prod` showing exactly what was promoted and when. Because commits are no longer squashed, each one should have a meaningful message.

Amended 2026-12-07: pull requests into `dev` were originally squash-merged. This changed so that separate commits stay visible in the history.
