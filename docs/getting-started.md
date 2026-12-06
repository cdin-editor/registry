# Getting started

## What is Registry?

Registry is a generic, consumer-independent command-line tool for
preparing products from independently released components. It checks a
Product Definition against one or more Catalog Indexes, resolves immutable
component releases, retrieves the exact declared source revisions or verifies
prebuilt package artifacts, and records the result in a Resolved Manifest.

Think of it as the step between **choosing component versions** and **building
the product**.

Registry does not replace the component repositories. Kernel, Runtime, Backend,
and Frontend remain responsible for their own source and releases. Registry
uses the release information they publish; CDIN uses the prepared result to
build and test the complete editor.

## Current stable release

Registry CLI/package **v1.0.1** is available as an immutable GitHub Release:
[Registry v1.0.1](https://github.com/cdin-editor/registry/releases/tag/v1.0.1).
The tag resolves to commit
`ed7c8fbe5513b6b0d6eb76d31191c696b98f8d27`.

The Release contains five native executable assets:

| Target | Asset |
| --- | --- |
| Linux x86_64 | `registry-linux-amd64` |
| Linux ARM64 | `registry-linux-arm64` |
| macOS x86_64 | `registry-darwin-amd64` |
| macOS ARM64 | `registry-darwin-arm64` |
| Windows x86_64 | `registry-windows-amd64.exe` |

It also contains the same-tag `catalog-index.json`, the
`registry-release-1.0.1.json` descriptor and `SHA256SUMS`. Download the
asset for the machine that will run Registry together with `SHA256SUMS`, then
verify the checksum before running it. Do not select an executable based only
on the runner filename; confirm the OS and architecture.

Registry v1.0.1 is a build-time CLI/package release. It is not a CDIN editor
release and is not linked into the product. CDIN's normal artifact-first
consumer acquires and verifies this Registry executable as a build tool.

## Run the published binary

For Linux x86_64, download the executable and the matching checksum file:

```sh
curl -fL -o registry https://github.com/cdin-editor/registry/releases/download/v1.0.1/registry-linux-amd64
curl -fL -o SHA256SUMS https://github.com/cdin-editor/registry/releases/download/v1.0.1/SHA256SUMS
grep '  registry-linux-amd64
Use Registry when you need to:

- prepare a product from independently released components;
- select compatible component versions instead of manually checking each one;
- collect the exact source commits used by a build;
- keep a record of what was selected;
- verify or recreate a previously prepared set of sources.

You do not need Registry to edit a file in an already built CDIN application.
It is a build-time tool.

## The five things to know

- **Component:** a product part, such as Kernel or Frontend.
- **Release:** one published version of a component, with information about
  where its source can be found.
- **Catalog:** a list of component releases that Registry is allowed to consider.
- **Product Definition:** a file that says which components and versions a
  product needs.
- **Workspace:** the directory Registry prepares after it finds a compatible
  selection.

The [Concepts](concepts.md) page explains these terms in more detail.

## Requirements

To use the published Registry binary, you do not need Go or a Registry
source checkout. The following tools are required only when you are developing
Registry itself and need to build it from source:

- Go 1.27.3;
- Python 3.11 or newer;
- GNU Make;
- Git;
- curl.

Install the Pipeline task runner used by this repository:

```sh
python -m pip install "git+https://github.com/m-mdy-m/pipeline.git@1682c520bb5be073eeaa07db03a254fb2e247545"
```

Clone and build:

```sh
git clone https://github.com/cdin-editor/registry.git
cd registry
make build
```

Check that the executable runs:

```sh
./build/registry --version
./build/registry help
./build/registry schema list
```

A release build reports the version encoded by its exact Git tag: tag
`v1.0.1` produces CLI version `1.0.1`. Untagged developer builds report
`development`. The release workflow checks that the tag resolves to the
checked-out commit and that this changelog contains the matching version.

## Your first validation

The repository contains a small example Product Definition:

```sh
./build/registry validate product-definition examples/product-definition.yaml
```

A successful validation prints an `OK` message. This checks the file's format
and required fields. It does not prove that the referenced component releases
exist in a Catalog.

To continue, read [Using Registry](using-registry.md). It shows how to supply a
Catalog, resolve versions, and prepare a Workspace.
 SHA256SUMS | sha256sum --check -
chmod +x registry
./registry --version
./registry help
```

Choose the asset for your OS/architecture from the table above. On macOS use
`shasum -a 256 --check` with the selected checksum entry; on Windows use a
SHA-256-capable checksum utility. The published binary path does not require
Go, Git or a Registry source checkout.

The remaining sections about Pipeline, Go, Git and `make build` describe
Registry contributor development, not ordinary consumer use.

## When do I need it?

Use Registry when you need to:

- prepare a product from independently released components;
- select compatible component versions instead of manually checking each one;
- collect the exact source commits used by a build;
- keep a record of what was selected;
- verify or recreate a previously prepared set of sources.

You do not need Registry to edit a file in an already built CDIN application.
It is a build-time tool.

## The five things to know

- **Component:** a product part, such as Kernel or Frontend.
- **Release:** one published version of a component, with information about
  where its source can be found.
- **Catalog:** a list of component releases that Registry is allowed to consider.
- **Product Definition:** a file that says which components and versions a
  product needs.
- **Workspace:** the directory Registry prepares after it finds a compatible
  selection.

The [Concepts](concepts.md) page explains these terms in more detail.

## Requirements

To use the published Registry binary, you do not need Go or a Registry
source checkout. The following tools are required only when you are developing
Registry itself and need to build it from source:

- Go 1.27.3;
- Python 3.11 or newer;
- GNU Make;
- Git;
- curl.

Install the Pipeline task runner used by this repository:

```sh
python -m pip install "git+https://github.com/m-mdy-m/pipeline.git@1682c520bb5be073eeaa07db03a254fb2e247545"
```

Clone and build:

```sh
git clone https://github.com/cdin-editor/registry.git
cd registry
make build
```

Check that the executable runs:

```sh
./build/registry --version
./build/registry help
./build/registry schema list
```

A release build reports the version encoded by its exact Git tag: tag
`v1.0.1` produces CLI version `1.0.1`. Untagged developer builds report
`development`. The release workflow checks that the tag resolves to the
checked-out commit and that this changelog contains the matching version.

## Your first validation

The repository contains a small example Product Definition:

```sh
./build/registry validate product-definition examples/product-definition.yaml
```

A successful validation prints an `OK` message. This checks the file's format
and required fields. It does not prove that the referenced component releases
exist in a Catalog.

To continue, read [Using Registry](using-registry.md). It shows how to supply a
Catalog, resolve versions, and prepare a Workspace.
