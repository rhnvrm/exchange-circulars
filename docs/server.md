# Go server for exchangecirculars.com

The Go server loads the Markdown archive at startup, builds metadata indexes and renders Markdown with Goldmark. It serves pages through Go templates and provides [full-text search](search-setup.md) through embedded Bleve.

## Local development

Run `just serve` at port 9999, or use `just build` followed by `./server.bin` at port 8080. Templates and static assets are embedded, so restart with a fresh build after editing them.

## Routes

| Path | Purpose |
| --- | --- |
| `/`, `/circulars/`, `/search` | Searchable register |
| `/circulars/{source}/` | Register scoped to an exchange or regulator |
| `/stocks/`, `/tags/` | Directories with links into the register |
| `/circulars/{source}/{year}/{slug}/` | Full circular detail |
| `/preview/{id}` | HTML fragment for expanded rows |
| `/api/search` | JSON results and contextual counts |
| `/feed.xml` | RSS with the same query filters |
| `/health` | Indexed count and build information |

## Published Docker image

The `Publish serving app image` workflow builds the root `Dockerfile` and pushes
the Go server image to `ghcr.io/rhnvrm/exchange-circulars` for Linux amd64.
It authenticates with the repository's automatic `GITHUB_TOKEN`; no registry
secret is required.

To publish a release after the workflow is merged, tag the desired commit:

```bash
git tag v1.0.0
git push origin v1.0.0
```

Choose a new version for each release. A stable tag such as `v1.0.0` publishes
`:1.0.0`, `:1.0`, `:latest`, and `:sha-<full-commit-sha>`. A prerelease such as
`v1.1.0-rc.1` publishes `:1.1.0-rc.1` and the commit tag without updating
`:latest` or the minor version alias. Publishing an older stable release also
moves `:latest` to that release. The version is embedded in the server through
the Dockerfile's `BUILD_VERSION` argument.

You can also run the workflow manually from GitHub Actions for a selected branch
or tag. Branch builds publish only the commit tag.

The image excludes the circular dataset. Mount a content directory to run it:

```bash
docker run --rm -p 8080:8080 \
  -e BASE_URL=http://localhost:8080 \
  -v "$PWD/hugo-site/content:/data/content:ro" \
  -v exchange-search:/data/search \
  ghcr.io/rhnvrm/exchange-circulars:latest
```

The mounted files must be readable by the image's non-root `app` user. The search directory must be writable by the same user. For
anonymous pulls, set the package visibility to public in its GitHub package
settings after the first publish. Otherwise authenticate with `docker login ghcr.io`.

For production, set `BASE_URL=https://exchangecirculars.com` so canonical URLs
and feed links use the public domain.

See [configuration](configuration.md) for environment variables.
