helm-repo-html
==============

A small Helm plugin that generates an `index.html` landing page for a Helm
chart repository, based on the repository's `index.yaml`.

Works with Helm 3 and Helm 4 on Linux and macOS.

## Quick Install

```bash
# Helm 4 (plugins installed from a git repository cannot be signature-verified)
helm plugin install --verify=false https://github.com/tjungbauer/helm-repo-html

# Helm 3
helm plugin install https://github.com/tjungbauer/helm-repo-html
```

Add `--version vX.Y.Z` to install a specific release. The install hook downloads
the binary of the matching GitHub release; set `SKIP_BIN_INSTALL=1` to skip the download.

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
| `-i`, `--input` | `index.yaml` | Repository index to read |
| `-o`, `--output` | `index.html` | File to write, `-` for stdout |
| `-t`, `--template` | `index.tpl` | Custom template (Go `html/template`). If not set explicitly and `index.tpl` does not exist, the built-in template is used. An explicitly given template that does not exist is an error. |
| `--title` | `Helm Charts` | Page title |
| `--description` | _(empty)_ | Optional introduction text shown below the title |
| `--repo-name` | `helm-charts` | Repository name used in the `helm repo add` example |
| `--repo-url` | _(empty)_ | Public repository URL; the `helm repo add` example is only shown when this is set |
| `--debug` | `false` | Verbose output (`helm --debug` / `HELM_DEBUG=true` work as well) |
| `--version` | | Print the version (`helm repo-html version` prints version, commit and build date) |

The output file is written atomically: if rendering fails, an existing
`index.html` is left untouched.

## Custom templates

Pass a [Go `html/template`](https://pkg.go.dev/html/template) with `-t`, or
place an `index.tpl` next to your `index.yaml` where it is picked up
automatically. Values are HTML-escaped automatically.

A complete, self-contained example (all versions per chart, deprecation badges,
install commands, dark mode) is available in [`examples/index.tpl`](examples/index.tpl):

```bash
curl -fsSLO https://raw.githubusercontent.com/tjungbauer/helm-repo-html/main/examples/index.tpl
helm repo-html --repo-name example --repo-url https://example.github.io/helm-charts
```

### Template data

| Field | Description |
|-------|-------------|
| `.Repo.Title`, `.Repo.Description`, `.Repo.Name`, `.Repo.URL` | Values of the corresponding flags |
| `.Entries` | Map of chart name to its list of versions (newest first), as found in `index.yaml` |
| `.Generated` | Time the index was generated (`time.Time`, zero if missing) |
| `.APIVersion` | API version of the index |

Each chart version in `.Entries` has these fields:

| Field | Description |
|-------|-------------|
| `.Name`, `.Version`, `.AppVersion`, `.Description` | Basic chart metadata |
| `.Home`, `.Icon`, `.Sources`, `.Keywords` | Links and keywords |
| `.Maintainers` | List with `.Name`, `.Email`, `.Url` |
| `.Deprecated` | `true` if the chart version is deprecated |
| `.KubeVersion` | Supported Kubernetes versions |
| `.Created` | Time the chart version was added (`time.Time`) |
| `.Urls` | Download URLs (may be empty) |
| `.Digest` | SHA256 digest of the chart archive |

Example: print the newest version of every chart.

```gotemplate
{{ range $name, $versions := .Entries }}
  {{ with $versions }}{{ $name }}: {{ (index . 0).Version }}{{ end }}
{{ end }}
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, tests and the
release process.

## Credits

Originally created by [Gavin Mogan (halkeye)](https://github.com/halkeye/helm-repo-html).
