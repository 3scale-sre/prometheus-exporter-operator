# Release

Releases are published by the shared implementation in
[3scale-sre/release-workflows](https://github.com/3scale-sre/release-workflows),
the same one `saas-operator` and `marin3r` use. It is the only writer of
versions, images, tags and the OLM catalog: **never bump `VERSION` by hand**, and
do not publish images from a laptop.

## What a merge to main does

```
merge to main
  └─ alpha-release.yaml                  (on: pull_request closed && merged, not automated/release)
       └─ operator-release.yaml          (reusable, pinned by SHA)
            ├─ make release-prepare      version bump + generated sources + bundle
            ├─ make release-check        unit + e2e
            ├─ make release-operator-*   operator image, pushed by digest
            ├─ make release-bundle*      bundle image, validated
            ├─ make release-catalog*     FBC entry rendered from the pushed bundle
            ├─ tag v<version> (+ api/v<version> for stable) and a GitHub release
            └─ state checkpoint on the "catalog" branch
```

Every merge therefore publishes an **alpha** (`X.Y.Z-alpha.N`, a GitHub
prerelease) and, once the platform Subscription points at the alpha channel,
rolls it out to `stg-saas`. A merged Dependabot PR is a staging deploy.

## Stable is a deliberate action

| Workflow | Version logic | Use |
|---|---|---|
| `new-stable-patch-release` | promotes the alpha line `main` is on (`0.9.3-alpha.2` → `0.9.3`), or the next patch when `main` is already stable | ship what staging has been running |
| `new-stable-minor-release` | next minor (`0.9.3` → `0.10.0`) | ship a feature line |

Both are `workflow_dispatch` and accept:

* `dry_run: true` — print the version that would be released, touch nothing;
* `version_override` — release an exact `X.Y.Z` instead of the computed one.

```bash
gh workflow run new-stable-patch-release --repo 3scale-sre/prometheus-exporter-operator --ref main \
  -f dry_run=true
```

## Where the state lives

| Artifact | Location |
|---|---|
| images | `quay.io/3scale-sre/prometheus-exporter-operator{,-bundle,-catalog}:v<version>`, `:latest` on the catalog |
| tags | `v<version>`, plus `api/v<version>` for stable |
| catalog state | the protected **`catalog`** branch: `catalog/prometheus-exporter-operator/**`, the last `bundle/` snapshot, and `release-state.json` |
| version identity | written by the publisher into `Makefile` and `internal/pkg/version/version.go` on the release snapshot |

`main` carries no release artifacts: `/bundle/`, `/bundle.Dockerfile` and
`/catalog/` are gitignored, and `VERSION` stays at the development identity
`0.0.0-dev`. The catalog image is built from `catalog.Dockerfile`, which serves
the file based catalog that the publisher restores from the `catalog` branch.

## Recovering a failed release

The publisher is idempotent and resumes from the phase recorded in
`release-state.json`:

* re-run the failed workflow — it continues from the last completed phase;
* re-running a *catalog* stage by hand does not help unless the working tree
  contains the restored catalog, so use the workflow;
* an alpha that failed before any image was published is superseded
  automatically by the next merge;
* `abandon` (unfinished releases that were already tagged or exposed through
  `:latest` cannot be abandoned) is only available from the CLI, not a workflow.

## Prerequisites this repository depends on

* `BUMP_TOKEN` is a 3scale-robot PAT published to the repository; the publisher
  refuses to run if the token authenticates as anyone else.
* The package must be allowed by the pinned `release-workflows` implementation
  (`operator_release.py` validates the package name).
* The `catalog` branch must exist. It is bootstrapped once, from the state of the
  last release published by the old manual flow.
* `monitoring.coreos.com` must exist on the target cluster: the bundle ships the
  operator's own ServiceMonitor, so an InstallPlan on a cluster without the
  prometheus-operator CRDs fails.
