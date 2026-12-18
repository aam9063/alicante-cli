# alicante.json.tmpl — Scoop manifest template for alicante-cli.

Placeholders in `<>` (rendered by `packaging/render.sh` from the release
checksums):

| Placeholder | What goes there |
|---|---|
| `<TAG>` | the release tag, `v0.1.0` |
| `<VERSION>` | the version without the leading `v`, `0.1.0` |
| `<SHA256_WINDOWS_AMD64>` | the sha256 of `alicante_<TAG>_windows_amd64.zip` |
| `<SHA256_WINDOWS_ARM64>` | the sha256 of `alicante_<TAG>_windows_arm64.zip` |

Scoop is Windows-only, so the manifest only references the two windows
archives (zip).

The manifest is not committed anywhere yet: the bucket repository does not
exist. It becomes live when the owner completes the two steps below.

## What the owner must create

1. A **public GitHub repository** `github.com/aam9063/scoop-bucket` with a
   `bucket/` directory. Scoop finds manifests there when a user runs:

   ```powershell
   scoop bucket add aam9063 https://github.com/aam9063/scoop-bucket
   scoop install aam9063/alicante
   ```

2. A **fine-grained personal access token** with `Contents: read and write`
   on that bucket repository, stored as the repository secret
   `HOMEBREW_TAP_GITHUB_TOKEN` of `alicante-cli` (one token covers both
   repositories if it is granted on both; the workflow names the variable
   that way for the two publish paths).

The release workflow (`.github/workflows/release.yml`) renders this
template with the new version and pushes the manifest; it skips cleanly
while the token or the bucket are missing.

## Alternative: let GoReleaser publish it

Once the bucket and the token exist, the `scoops` block of
`.goreleaser.yaml` (uncomment it) publishes the manifest in the same
GoReleaser run as the release, using the same token. The template in this
directory is then redundant and can be removed. Choose one path, not both.
