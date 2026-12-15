# ADR 0009: Version the API by milestone

Status: accepted

## Context

The API reports its version on `/v1/health`, read from `var version` in `apps/api/cmd/api/main.go`. There is no release process yet: no tags, no deploy, no image registry. The roadmap has a defined end of the MVP, which gives natural release points.

## Decision

- Versions follow [Semantic Versioning](https://semver.org). Releases are annotated git tags named `vMAJOR.MINOR.PATCH`.
- While the version is `0.y.z`, the minor number is the milestone: `0.1.0` closes Milestone 1, `0.2.0` closes Milestone 2, and so on.
- The patch number is for fixes made after a milestone release, for example `0.2.1`.
- `1.0.0` is the MVP definition of done in [ROADMAP.md](../ROADMAP.md), not Milestone 8. If the MVP is finished before a later milestone, `1.0.0` ships then.
- After `1.0.0`, breaking API changes raise the major number, new endpoints raise the minor number, and fixes raise the patch number.
- Until the release process exists, a release is created by hand: bump `version` in `main.go` in the pull request that closes the milestone, merge it into `dev`, then tag the merge commit.
- Automating this (a release tool, and stamping the version at build time instead of editing `main.go`) is issue #11, in Milestone 8.

## Consequences

The version says how far the project has come, which suits a portfolio project with a fixed roadmap. Until #11 is done, `main.go` is edited by hand once per release, and the tag and the reported version can drift if that bump is forgotten. The scheme does not need to change when the automation arrives, so #11 only decides how the version is produced, not what it means.
