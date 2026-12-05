# Continuous Integration and Releases

What CI verifies on every push and pull request, and how a release is tagged and published.
Read it when a change on `main` needs a release or a CI run fails.

Status: current

`.github/workflows/ci.yml` runs on every push to `main`, every pull request, and every `v*` tag: the `check` recipe of the root `justfile`, which is the one list of what is verified, and a Docker build of the example service.
CI does not block a merge: the local `just check` is the merge gate, and the CI run after a merge is read to its end.

Releases are SemVer tags (`vMAJOR.MINOR.PATCH`) on `main` published as GitHub releases.
The repository is versioned as a whole; there are no independently versioned components.
Every change that lands on `main` and is meant to be consumed is followed by a release.
`just release-next patch|minor|major` (or `just release vX.Y.Z`) verifies the tree, runs the checks, creates an annotated tag, pushes it, and publishes the release with generated notes.
Published tags are never moved or deleted; a wrong release is followed by a new patch version.

## Release steps

1. Land the change on `main` and wait for CI to pass.
2. Choose the bump: `patch` for fixes and doc-only changes, `minor` for new patterns, packages or recipes that stay backward compatible, `major` for changes that require consumers of the template to restructure (layer model, module layout, justfile contract).
3. Run `just release-next <patch|minor|major>`, or `just release vX.Y.Z` for an explicit version.
   The recipe refuses to run on a dirty tree, off `main`, when `main` is not in sync with `origin/main`, or when the tag already exists.
4. Confirm with `gh release view <tag>`.

`just version` prints the latest tag; `just next-version <level>` previews the next one.
