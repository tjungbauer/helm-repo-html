helm-repo-html
==============

A small Helm plugin that generates an `index.html` landing page for a Helm
chart repository, based on the repository's `index.yaml`.

## Quick Install

```bash
# Helm 4 (plugins installed from a git repository cannot be signature-verified)
helm plugin install --verify=false https://github.com/tjungbauer/helm-repo-html

# Helm 3
helm plugin install https://github.com/tjungbauer/helm-repo-html
```

Add `--version vX.Y.Z` to install a specific release. The install hook downloads
the binary of the matching GitHub release; set `SKIP_BIN_INSTALL=1` to skip the download.

## Releasing

1. Set the new version in `plugin.yaml` (e.g. `version: "0.1.0"`) and merge it to `main`.
2. Tag and push: `git tag v0.1.0 && git push origin v0.1.0`

The release workflow fails if the tag does not match the version in `plugin.yaml`.
After publishing, it installs the plugin with Helm 3 and Helm 4 on Linux and macOS
to verify the release.

## Quick Usage

```bash
# Generate your yaml and html
helm repo index ./ --url https://example.github.io/helm-charts
helm repo-html --repo-name example --repo-url https://example.github.io/helm-charts
# Now save the two files
git add index.yaml index.html
git commit -m "Update release"
git push
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-i`, `--input` | `./index.yaml` | Repository index to read |
| `-o`, `--output` | `./index.html` | File to write, `-` for stdout |
| `-t`, `--template` | `./index.tpl` | Custom template (Go `html/template`); the built-in template is used if the file does not exist |
| `--title` | `Helm Charts` | Page title |
| `--description` | _(empty)_ | Optional introduction text shown below the title |
| `--repo-name` | `helm-charts` | Repository name used in the `helm repo add` example |
| `--repo-url` | _(empty)_ | Public repository URL; the `helm repo add` example is only shown when this is set |

## Custom templates

A custom template receives the following data:

| Field | Description |
|-------|-------------|
| `.Entries` | Map of chart name to its list of versions (newest first), as found in `index.yaml` |
| `.Generated` | Timestamp of the index |
| `.APIVersion` | API version of the index |
| `.Repo.Name`, `.Repo.URL`, `.Repo.Title`, `.Repo.Description` | Values of the corresponding flags |

## Credits

Originally created by [Gavin Mogan (halkeye)](https://github.com/halkeye/helm-repo-html).
