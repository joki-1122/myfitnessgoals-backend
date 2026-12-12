# Releasing

How a backend release is cut. Steps 2–4 change shared branches, so **get an explicit "yes" before each one**.

## Branch model

- All work lands on `dev` through PRs. Every push to `dev` that touches `myfitnessgoals-api/**` runs CD (`.github/workflows/cd.yml`), which builds `ghcr.io/your-org/myfitnessgoals-api:latest` for the dev server.
- `main` only receives release merges from `dev` and hotfixes.
- A release is a **merge commit** on `main` titled `release: vX.Y.Z - <short summary>`, plus an **annotated** tag `vX.Y.Z` on that commit.
- `main` is never merged back into `dev`. Seeing old release commits in `origin/dev..origin/main` is expected.
- Versions follow semver: **patch** for fixes (the default), **minor** for new features, **major** for breaking API changes. There is no version file to bump; the tag is the version.

## 1. Pre-flight

```bash
git fetch origin --tags
git describe --tags --abbrev=0 origin/main   # last release, e.g. v1.0.9
git log --oneline origin/main..origin/dev    # what will ship
gh run list --branch dev --limit 5           # CI on dev must be green
cd myfitnessgoals-api && go test ./...
```

Check that new migrations have already run on the dev server (see `.steering/workflows/migrations.md`). Then agree with the owner on the next version.

## 2. Open the release PR (`dev → main`)

Use the `release-pr-dev-main` skill: dry-run it first and show the title and body. If the skill isn't available, run:

```bash
gh pr create --base main --head dev --title "release: vX.Y.Z - <short summary>" --body-file <notes.md>
```

## 3. Merge it with a merge commit

```bash
gh pr checks <PR#> --watch
gh pr merge <PR#> --merge --subject "release: vX.Y.Z - <short summary>"
```

Never squash, rebase or pass `--delete-branch` (that would delete `dev`). Never push to `main` directly or force-push it.

## 4. Tag the release commit

```bash
git fetch origin
git log -1 --oneline origin/main             # must be the release merge commit
git tag -a vX.Y.Z -m "vX.Y.Z" origin/main
git push origin vX.Y.Z
```

Never move, delete or re-push a tag. If a tag is wrong, stop and ask.

## 5. Deploy to production

Merging to `main` or pushing a tag **does not trigger any workflow**, so production is deployed by hand. Ask the owner before deploying, and make sure the release's migrations run before the new API starts.

## Hotfix

1. Branch `hotfix/<slug>` from `main`, open a PR to `main`, and merge it with a merge commit.
2. Tag a **patch** version on `main` and deploy it.
3. **Bring the same fix to `dev`** (cherry-pick it into a `fix/<slug>` branch and open a PR to `dev`). Otherwise the dev server runs without it and the next release has to resolve it again.

## MCP server

The MCP server has its own versions, which don't follow the API's. Publishing a GitHub Release tagged `mcp-server/vX.Y.Z` runs `.github/workflows/release-mcp-server.yml`, which builds the binaries and attaches them:

```bash
gh release create mcp-server/vX.Y.Z --title "MCP Server vX.Y.Z" --notes "<notes>"
```

## After a release

Use the `partner-changelog` skill for a non-technical summary across all three repos.
