# Contributing

Open an issue or pull request on [GitHub](https://github.com/joshuagrisham/grafana-gcx-on-prem-oauth-plugin). You need Node.js 24.5 or later, the Go version in `go.mod`, [Mage](https://magefile.org/), and Docker.

## Run the plugin locally

```bash
npm install
npm run dev               # frontend build, in watch mode
mage -v build:linux       # backend build
npm run server            # Grafana at http://localhost:3000 (admin/admin)
```

`npm run server` uses the latest Grafana. To use another version, set `GRAFANA_VERSION`, for example `GRAFANA_VERSION=12.3.0 npm run server`.

To test several organizations and roles, run `./scripts/setup-test-orgs.sh` while Grafana is running.

## Run the checks

```bash
npm run typecheck
npm run lint
npm run test:ci
mage test
npm run e2e               # needs Grafana from `npm run server`
```

## Install an unsigned build

Extract the packaged zip into the plugin directory of Grafana, allow the unsigned plugin, and restart Grafana:

```bash
unzip joshuagrisham-gcxonpremoauth-app-<version>.zip -d /var/lib/grafana/plugins/
echo "GF_PLUGINS_ALLOW_LOADING_UNSIGNED_PLUGINS=joshuagrisham-gcxonpremoauth-app" >> /etc/default/grafana-server
systemctl restart grafana-server
```

## Release

1. Update `version` in `package.json` with `npm version <version> --no-git-tag-version`, and add a section to `CHANGELOG.md`.
2. Merge the change to `main`.
3. Tag the merge commit with `v<version>` and push the tag. The release workflow builds the plugin and creates a draft GitHub release with the zip and its SHA1 checksum.
4. Publish the draft release, then submit the zip as described in [Publish or update a plugin](https://grafana.com/developers/plugin-tools/publish-a-plugin/publish-a-plugin).
