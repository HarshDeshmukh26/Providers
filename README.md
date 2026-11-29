# FragAI Providers

Owned provider source and image builds for FragAI. The initial migration uses
the exact community and enterprise `v0.26.0` source snapshots. It preserves
provider IDs and executable paths.
Phase 7 Step 3A uses FRAGAI_ configuration names for
new provider bundles. Build them with the matching
governance-platform Step 3A branch. Auth daemon settings supplied internally
by the platform retain their existing names.

Step 3B bundles use `/fragai-providers` and `FRAGAI_*` daemon settings.
When building Governance Platform with a rebuilt bundle, set the matching
`PROVIDERS_IMAGE_ROOT`, `ENTERPRISE_PROVIDERS_IMAGE_ROOT`, or
`ENCRYPTION_BINS_IMAGE_ROOT` build argument to `/fragai-providers` along
with the corresponding image override. Each currently pinned bundle carries
its original directory layout.

## Build locally

Docker with BuildKit is required. Neither a cloud build server nor registry
credentials are needed to build these source snapshots locally.

```sh
docker build --target providers -t ghcr.io/harshdeshmukh26/fragai-providers:v0.26.0-fragai.1 .
docker build --target enterprise-providers -t ghcr.io/harshdeshmukh26/fragai-enterprise-providers:v0.26.0-fragai.1 .
docker build --target encryption-bins -t ghcr.io/harshdeshmukh26/fragai-encryption-bins:v0.26.0-fragai.1 .
```

For faster development builds, pass `--build-arg COMPRESS_BINARIES=false`.
The release default compresses and verifies the packaged binaries with UPX.
All targets include their source licenses and `sources.lock.env` provenance.
The root Dockerfile is the build entry point for the maintained community and
enterprise bundles. It uses checksummed local copies of the four upstream Go
dependencies under `third_party/go`, including the exact OAuth2 Proxy fork.
Go still downloads other dependencies from the public module proxy and
verifies their checksums. The build excludes Obot modules from that proxy
and disables direct Go VCS downloads.
The encryption target builds the exact recorded AWS, Azure, and GCP snapshots
under `encryption/`, without cloning upstream repositories. It keeps the
installed executable names, CLI interfaces, and version metadata keys. Cloud
encryption binaries retain the upstream packager's uncompressed static build.

## Validate

With Go matching the modules' `go` directives installed, run:

```sh
bash scripts/test.sh
bash scripts/test-encryption.sh
```

CI verifies the tracked snapshots against `third_party/go/sources.lock.json`
before running these suites with the same Go download policy and an empty
dependency cache.

The governance-platform migration tooling additionally compares provider
manifests and executable paths against its installed baseline. A successful
package build does not establish a successful live login, model request, or
cloud KMS operation; test those with the appropriate test accounts before
production cutover.

## Publish

The workflow builds all three image targets and runs provider tests. Version tags
matching `v*` publish versioned multi-architecture images only after tests pass.
Manual runs validate without publishing. Package publishing uses the
repository's scoped `GITHUB_TOKEN` with `packages: write`; no PAT is committed.

New GHCR packages can initially be private even when the source is public.
Set the image packages to public in GitHub package settings and verify an
anonymous pull before using them as public application defaults. Keep the
source repository's visibility unchanged unless the owner explicitly changes it.

## Consume in the application

The existing application Dockerfile already accepts image overrides:

```sh
docker build \
  --build-arg PROVIDERS_IMAGE=ghcr.io/harshdeshmukh26/fragai-providers:v0.26.0-fragai.1 \
  --build-arg ENTERPRISE_PROVIDERS_IMAGE=ghcr.io/harshdeshmukh26/fragai-enterprise-providers:v0.26.0-fragai.1 \
  --build-arg ENCRYPTION_BINS_IMAGE=ghcr.io/harshdeshmukh26/fragai-encryption-bins:v0.26.0-fragai.1 \
  -t fragai:provider-candidate .
```

Run that command from the application repository, after all three images are
published and accessible. Existing application defaults remain in place until
their migration gates have passed. Production should
record the tested image digests as well as the version tags.

## STDIO runtime package

The Phase 4.1 STDIO wrapper is maintained under `runtime/stdio-wrapper` in this
repository. Its independent build preserves the original MMMCP v0.1.2 source,
Node/NPX and Python/UVX tooling, and 60 locked system packages per architecture.
The component README documents local builds, provenance and compatibility
checks. Auth/model/encryption implementations and existing release tags are
unchanged by this addition.

The separate `runtime-stdio.yml` workflow runs source tests and baseline
comparisons on AMD64 and ARM64. An explicit
`fragai-stdio-v0.26.0-fragai.4-rc.1` tag publishes
`ghcr.io/harshdeshmukh26/fragai-stdio-wrapper:v0.26.0-fragai.4-rc.1`
using this repository's scoped package token. The tag must match the component
source lock. The existing `v*` provider-release workflow is unchanged.

The registry owner stays `harshdeshmukh26`; `Providers` is the source repository
associated with the package. After publication, verify public visibility and
anonymous pulls before any application-default change.

The [v0.26.0-fragai.4-rc.1 release record](runtime/stdio-wrapper/releases/v0.26.0-fragai.4-rc.1.md)
contains the published digest, source commit and passing public-pull checks.

## HTTP webhook converter package

The Phase 4.2 converter is maintained under `runtime/http-webhook-converter`.
It preserves the exact mcp-images v0.26.0 application files, Node/npm versions,
dependency graph, MCP sessions, webhook signatures and HTTP-status decisions.
Its component README documents local builds and compatibility checks.

The dedicated `runtime-webhook.yml` workflow validates AMD64 and ARM64.
Publication requires an explicit `fragai-webhook-` tag matching the component
source lock, or a manual publication request. The release job reruns both
architecture checks before pushing the exact tested images. It does not
change application defaults. Verify package visibility and anonymous pulls
before a separate application/backend cutover.

## MCP search and discovery package (local review)

Phase 4.3 packaging is under `runtime/mcp-discovery`. It preserves the exact
obot-mcp-server v0.2.0 source, dependency lock and all four discovery/connection
tools. See the component README for local builds and baseline comparisons.
Redistribution terms are still pending. The owner explicitly instructed this
candidate's publication based on their stated redistribution permission; the
release-specific record is retained in its source lock and image notices.
The dedicated `runtime-discovery.yml` job verifies that record before registry
login. No upstream licence is invented. Application defaults are unchanged.

## Remaining dependencies

Community and enterprise provider modules use paths under
`github.com/HarshDeshmukh26/Providers`. Their shared helpers resolve from
local directories. The pinned enterprise auth and Gemini helper snapshots
have their own module paths, distinct from the community helper copies.
`third_party/go/sources.lock.json` records upstream revisions and hashes
alongside the hashes of the locally patched sources. See
`THIRD_PARTY_NOTICES.md` for attribution and the Governance Platform
migration plan for release sequencing.
