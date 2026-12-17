# alicante.rb.tmpl — Homebrew formula template for alicante-cli.

Placeholders in `<>` (rendered by `packaging/render.sh` from the release
checksums):

| Placeholder | What goes there |
|---|---|
| `<TAG>` | the release tag, `v0.1.0` |
| `<VERSION>` | the version without the leading `v`, `0.1.0` |
| `<SHA256_<OS>_<ARCH>>` | the sha256 of the archive `alicante_<TAG>_<os>_<arch>.tar.gz` of the release |

The formula is not committed anywhere yet: the tap repository does not exist.
It becomes live when the owner completes the two steps below.

## What the owner must create

1. A **public GitHub repository** `github.com/aam9063/homebrew-tap` with a
   `Formula/` directory. Homebrew finds formulas there when a user runs:

   ```sh
   brew tap aam9063/tap https://github.com/aam9063/homebrew-tap
   brew install aam9063/tap/alicante
   # or, once the tap is in Homebrew's index: brew install aam9063/tap/alicante
   ```

2. A **fine-grained personal access token** with `Contents: read and write`
   on that tap repository only, stored as the repository secret
   `HOMEBREW_TAP_GITHUB_TOKEN` of `alicante-cli`. The release workflow
   (`.github/workflows/release.yml`) uses it to render this template with
   the new version and push the formula; it skips cleanly while the token
   or the tap are missing.

## Alternative: let GoReleaser publish it

Once the tap and the token exist, the `brews` block of `.goreleaser.yaml`
(uncomment it) publishes the formula in the same GoReleaser run as the
release, using the same `HOMEBREW_TAP_GITHUB_TOKEN`. The template in this
directory is then redundant and can be removed. Choose one path, not both.
