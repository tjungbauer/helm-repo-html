# Contributing

Thanks for your interest in helm-repo-html! Bug reports, ideas and pull
requests are welcome.

- **Bugs and feature requests:** open an [issue](https://github.com/tjungbauer/helm-repo-html/issues).
- **Security problems:** please do not open a public issue. Use
  [private vulnerability reporting](https://github.com/tjungbauer/helm-repo-html/security/advisories/new) instead.

## Development setup

You need:

- [Go](https://go.dev/dl/) (latest stable release)
- [Helm](https://helm.sh/docs/intro/install/) 3 or 4, to test the plugin end to end
- [shellcheck](https://www.shellcheck.net/), for changes to `install-binary.sh`
- optional: [GoReleaser](https://goreleaser.com/install/) and
  [actionlint](https://github.com/rhysd/actionlint), for changes to the release
  configuration or the GitHub workflows

## Project layout

| Path | Purpose |
|------|---------|
| `main.go` | The whole CLI, including the built-in template |
| `main_test.go`, `testdata/` | Tests and the test repository index |
| `examples/index.tpl` | Example custom template (covered by the tests) |
| `plugin.yaml` | Helm plugin manifest; its `version` defines the release version |
| `install-binary.sh` | Plugin install/upgrade hook, downloads the release binary |
| `.goreleaser.yaml` | Release build configuration |
| `.github/workflows/` | CI (`ci.yaml`), CodeQL and the release workflow |

## Build and test

```bash
go build ./...
go test ./...
go vet ./...
gofmt -l .                    # must print nothing
go mod tidy -diff             # must print nothing
shellcheck install-binary.sh
```

Run the binary directly against the test index:

```bash
go run . -i testdata/index.yaml -o -
go run . -i testdata/index.yaml -t examples/index.tpl -o /tmp/example.html
```

To regenerate `testdata/index.yaml`, package a few test charts and run
`helm repo index <dir> --url https://example.org/charts`. The tests expect the
charts `alpha` (versions 1.1.0 and 1.0.0) and `beta` (0.1.0, deprecated).

### Testing the plugin with Helm

Install your working copy as a plugin, without downloading a release binary:

```bash
go build -o bin/helm-repo-html .
SKIP_BIN_INSTALL=1 helm plugin install .
helm repo-html --help

# after code changes, rebuilding is enough (the plugin is a symlink to the checkout)
go build -o bin/helm-repo-html .

# remove it again
helm plugin uninstall repo-html
```

To avoid touching your real Helm setup, point Helm at a temporary directory
first:

```bash
export HELM_DATA_HOME=$(mktemp -d) HELM_CONFIG_HOME=$(mktemp -d) HELM_CACHE_HOME=$(mktemp -d)
```

### Testing the release build

```bash
goreleaser check
goreleaser release --snapshot --clean   # builds all archives into dist/
```

## Pull requests

1. Create a branch from `main`.
2. Make your change and add or update tests. Bug fixes should come with a test
   that fails without the fix.
3. Update `README.md` if you change flags, template data or behaviour.
4. Open a pull request against `main`.

`main` is protected:

- Changes go through pull requests.
- These checks must pass: `go`, `shellcheck`, `goreleaser-snapshot`,
  `Analyze` (CodeQL), and `helm-plugin (ubuntu-latest, v3.22.2)` /
  `helm-plugin (ubuntu-latest, v4.3.3)`, which install the plugin from the
  checkout and run it through Helm 3 and Helm 4. If you rename a CI job or
  change the Helm versions, update the required checks in the ruleset as well.
- Commits on `main` must be signed. Pull requests are squash-merged, so GitHub
  signs the resulting commit. If you want your own commits to show as verified,
  see [signing commits](https://docs.github.com/en/authentication/managing-commit-signature-verification/signing-commits).

## Releasing (maintainers)

The version in `plugin.yaml` is the single source of truth.

1. Open a pull request that sets the new version in `plugin.yaml`, e.g.
   `version: "0.3.0"`, and merge it.
2. Tag the merged commit on `main` and push the tag:

   ```bash
   git switch main && git pull
   git tag -s v0.3.0 -m "v0.3.0"
   git push origin v0.3.0
   ```

3. The `release` workflow:
   - fails if the tag does not match the version in `plugin.yaml`,
   - builds and publishes the GitHub release with GoReleaser,
   - installs the published plugin like a user would (Linux with Helm 3 and
     Helm 4, macOS with Helm 4) to verify that it can be installed.

If only `verify-install` jobs fail with GitHub infrastructure errors (e.g. "The
job was not acquired by Runner of type hosted" – GitHub's macOS arm64 runners
are often unavailable due to capacity constraints), the release itself is fine.
Re-run just the failed jobs; the `goreleaser` job is not repeated:

```bash
gh run list --workflow release --limit 1     # find the run ID
gh run rerun <run-id> --failed
```

Alternatively, verify the release on a Mac yourself, without touching your
Helm setup:

```bash
export HELM_DATA_HOME=$(mktemp -d) HELM_CONFIG_HOME=$(mktemp -d) HELM_CACHE_HOME=$(mktemp -d)
helm plugin install --verify=false https://github.com/tjungbauer/helm-repo-html --version vX.Y.Z
helm repo-html --version
```

Never re-push or move a release tag to retry a release.

## License

By contributing, you agree that your contributions are licensed under the
[MIT License](LICENSE).
