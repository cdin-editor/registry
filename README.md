# Component Registry

Registry is a generic, consumer-independent component delivery engine. It turns declarative product requirements and one or more Catalog Indexes into a reproducible source Workspace, a Resolved Manifest, and a Resolution Report.

A product supplies **what it needs**. Component publishers supply immutable **release metadata**. A Catalog Index makes those releases discoverable. Registry validates the inputs, resolves versions and contracts, collects the exact declared source revisions, and prepares the Workspace.

Registry does not infer component identity from repository names, inspect a consumer's source tree, or contain product-specific component lists and workflows. Component and repository topology is described only by the published Release Metadata data. The same engine can serve unrelated products without product-specific code.

## Responsibilities

- **Component publishers** own component source, package versions, tests, and immutable Component Release Metadata.
- **Catalog publishers** maintain Catalog Index data that references immutable Release Metadata by URI and SHA-256 digest.
- **Consumers** provide Product Definitions and own integration, builds, product tests, packaging, and launch.
- **Registry** owns Catalog ingestion, metadata validation, dependency and contract resolution, update discovery, immutable source collection, Workspace preparation, and Manifest/report generation.

Registry is a build-time delivery-plane tool. It does not compile or execute collected source, and it is not a runtime dependency of a product or component.

## Current stable release

The current stable Registry CLI/package is **v1.0.1**. The immutable
`v1.0.0` release remains unchanged; v1.0.1 is a forward-only patch that fixes
Manifest schema-version selection when artifact delivery and ADR-0028
publication provenance are combined, and adds scoped GitHub Release discovery
authentication for Actions.

- Release: [Registry v1.0.1](https://github.com/cdin-editor/registry/releases/tag/v1.0.1)
- Immutable tag-resolved commit: `ed7c8fbe5513b6b0d6eb76d31191c696b98f8d27`
- GitHub Release ID: `446233916`
- Release assets: five native executables (Linux x86_64/ARM64, macOS
  x86_64/ARM64 and Windows x86_64), the same-tag `catalog-index.json`,
  `registry-release-1.0.1.json` descriptor and `SHA256SUMS`.

Use the prebuilt executable for normal consumer operation. Build Registry from
source only when developing the Registry CLI itself. Registry is a build-time
delivery tool and is not linked into the prepared product.

The Registry CLI/package version is independent of the Spec release,
Registry Data Contract schemas and any downstream product release. In
particular, Registry v1.0.1 does not mean CDIN itself is at version 1.0.1.

See [Registry 1.0.x release acceptance](docs/release-readiness-1.0.0.md) and
[Registry issue #71](https://github.com/cdin-editor/registry/issues/71) for
the published-release evidence and the remaining CLI/conformance gates.

## Catalog data in this repository

Version-controlled Catalog Index snapshots may be stored under:

`catalogs/<catalog-id>/catalog-index.json`

For example, this repository carries the `cdin-components` Catalog at `catalogs/cdin-components/catalog-index.json`. It is data consumed by the generic Registry engine, not a CDIN-specific code path. A consumer can pin a Registry commit and pass the Catalog path from that exact checkout to the CLI. That makes the engine and the Catalog source definitions reproducible together.

Catalog Index 1.0.x supports a static `entries` list of immutable version/metadata-URI/digest records. Catalog Index 1.1.x+ supports dynamic `release_sources`: each source maps one component/variant to its GitHub repository and tag prefix. Registry derives the candidate version from each GitHub Release tag, resolves that tag to its exact commit, and verifies the canonical Release Metadata asset, digest, publication identity, and source revision before exposing the candidate. The `cdin-components` Catalog uses dynamic sources for Backend, Kernel, Runtime, and Frontend Core, TUI, and GUI-SDL; component versions are not duplicated as manually maintained numbers in the Catalog.

## Typical workflow

1. A component maintainer creates a versioned Git tag and publishes a GitHub Release containing canonical Component Release Metadata assets.
2. The Catalog publisher maps each component/variant to its repository and tag prefix; it does not copy package version numbers into a second list.
3. A consumer supplies a Product Definition describing its root components and version constraints.
4. Registry derives versions from GitHub Release tags, resolves each tag to its exact commit, verifies the matching metadata asset and publication identity, then resolves dependencies and contracts.
5. Registry collects exact Git revisions and publishes a Workspace, Resolved Manifest, and Resolution Report.
6. The consumer builds and tests the prepared Workspace.

## Quick start

### Consumers: run the published binary

The following example downloads the Linux x86_64 v1.0.1 executable. Select
the matching asset from the platform table in
[Getting started](docs/getting-started.md) for other targets.

```sh
curl -fL -o registry https://github.com/cdin-editor/registry/releases/download/v1.0.1/registry-linux-amd64
curl -fL -o SHA256SUMS https://github.com/cdin-editor/registry/releases/download/v1.0.1/SHA256SUMS
grep '  registry-linux-amd64

Validate a Product Definition:

```sh
./build/registry validate product-definition ./product-definition.yaml
```

Resolve against a Catalog:

```sh
./build/registry resolve \
  --product ./product-definition.yaml \
  --catalog ./catalogs/cdin-components/catalog-index.json \
  --allow-host raw.githubusercontent.com \
  --allow-host github.com
```

Prepare a Workspace:

```sh
./build/registry prepare \
  --product ./product-definition.yaml \
  --catalog ./catalogs/cdin-components/catalog-index.json \
  --allow-host raw.githubusercontent.com \
  --allow-host github.com \
  --output ./build/prepared
```

The example Catalog path is a local file. Registry itself performs the remote metadata and Git retrieval. Explicit `--allow-host` entries are transport security policy; they are not component mappings or product configuration. The output directory must not already exist.

## Learn Registry

- [Getting started](docs/getting-started.md)
- [Concepts](docs/concepts.md)
- [Using Registry](docs/using-registry.md)
- [Product Definitions](docs/product-definition.md)
- [Catalogs and releases](docs/catalogs.md)
- [Commands](docs/commands.md)
- [Outputs](docs/outputs.md)
- [Examples](docs/examples.md)
- [Limitations and security](docs/limitations.md)
- [Development](docs/development.md)
- [Registry 1.0.x release acceptance](docs/release-readiness-1.0.0.md)

## Build Registry

Requirements: Go 1.27.3, Python 3.11 or newer, GNU Make, Git, and curl.

```sh
python -m pip install "git+https://github.com/m-mdy-m/pipeline.git@1682c520bb5be073eeaa07db03a254fb2e247545"
git clone https://github.com/cdin-editor/registry.git
cd registry
make build
make check
```

The executable is written to `build/registry`. Release builds take their version from the exact Git tag checked out for that build (for example, `v1.0.1` produces `1.0.1`). An untagged developer build reports `development`; the release workflow rejects a tag/commit mismatch. This source-build procedure is for Registry contributors; consumers should normally use the matching prebuilt v1.0.1 asset for their native target.

## License

GPL-3.0-or-later. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
 SHA256SUMS | sha256sum --check -
chmod +x registry
./registry --version
./registry help
```

### Contributors: build Registry from source

Source-build commands require Go, Git and the repository's contributor toolchain.
They are not needed to run the published consumer binary.

```sh
make build
./build/registry help
```

Validate a Product Definition:

```sh
./build/registry validate product-definition ./product-definition.yaml
```

Resolve against a Catalog:

```sh
./build/registry resolve \
  --product ./product-definition.yaml \
  --catalog ./catalogs/cdin-components/catalog-index.json \
  --allow-host raw.githubusercontent.com \
  --allow-host github.com
```

Prepare a Workspace:

```sh
./build/registry prepare \
  --product ./product-definition.yaml \
  --catalog ./catalogs/cdin-components/catalog-index.json \
  --allow-host raw.githubusercontent.com \
  --allow-host github.com \
  --output ./build/prepared
```

The example Catalog path is a local file. Registry itself performs the remote metadata and Git retrieval. Explicit `--allow-host` entries are transport security policy; they are not component mappings or product configuration. The output directory must not already exist.

## Learn Registry

- [Getting started](docs/getting-started.md)
- [Concepts](docs/concepts.md)
- [Using Registry](docs/using-registry.md)
- [Product Definitions](docs/product-definition.md)
- [Catalogs and releases](docs/catalogs.md)
- [Commands](docs/commands.md)
- [Outputs](docs/outputs.md)
- [Examples](docs/examples.md)
- [Limitations and security](docs/limitations.md)
- [Development](docs/development.md)
- [Registry 1.0.x release acceptance](docs/release-readiness-1.0.0.md)

## Build Registry

Requirements: Go 1.27.3, Python 3.11 or newer, GNU Make, Git, and curl.

```sh
python -m pip install "git+https://github.com/m-mdy-m/pipeline.git@1682c520bb5be073eeaa07db03a254fb2e247545"
git clone https://github.com/cdin-editor/registry.git
cd registry
make build
make check
```

The executable is written to `build/registry`. Release builds take their version from the exact Git tag checked out for that build (for example, `v1.0.1` produces `1.0.1`). An untagged developer build reports `development`; the release workflow rejects a tag/commit mismatch. This source-build procedure is for Registry contributors; consumers should normally use the matching prebuilt v1.0.1 asset for their native target.

## License

GPL-3.0-or-later. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
