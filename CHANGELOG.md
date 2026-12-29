# Changelog

## 0.2.0

- **Breaking:** Require Grafana 12.3.0 or later.
- Ask the user to approve the request on the Authorize page before creating a token. Previously, opening
  the page created a token immediately.
- Show the reason when creating a token on the Authorize page fails, such as reaching the token limit.
- Fix the gcx, cURL, and MCP snippets on the "Client setup" page for the current gcx configuration format.
- Support Grafana 13 and React 19.
- Update the Grafana Plugin Go SDK and the build tooling to their latest versions.

## 0.1.2 (2026-05-29)

- Add optional `BACKEND_URL` environment variable to allow overriding the URL the backend service
  should use when communicating with the Grafana API. This can be necessary to override in case your
  Grafana instance is behind a reverse proxy or has a custom URL.
- Add optional `BACKEND_INSECURE_TLS` environment variable to allow for ignoring TLS certificate
  handshake issues when the backend service communicates with the Grafana API.

## 0.1.1 (2026-05-29)

Upgrade to latest Grafana Plugin Go SDK and fix various dependency and linting issues as a result.

## 0.1.0 (2026-05-29)

Initial preview release of the gcx On-Prem OAuth Grafana app plugin.

### Features

- Per-user service account token management UI under `/a/joshuagrisham-gcxonpremoauth-app/tokens`,
  allowing each Grafana user to create and revoke their own API tokens without administrator
  involvement.
- "Client setup" page that provides support for users to set up various client tools.
- OAuth-style authorization page (`/authorize`) that mints a one-shot token and redirects back to
  a loopback `callback_port`, enabling browser-based login flows for CLI tools such as `gcx`.
- Backend cleanup process that prunes expired tokens, deletes orphaned service accounts when the
  owning user is removed or disabled, and syncs role changes from the user to the service account.
- Two authentication modes for the plugin's backend to talk to the Grafana API:
  - Per-organization service account token configured via the plugin settings page
  - Basic Auth with a `GrafanaAdmin` user's credentials set in environment variables
- Configurable limits via environment variables: maximum tokens per user, maximum token TTL,
  cleanup interval, and cleanup grace period.

### Security

- Token operations are authorized server-side by verifying the target token belongs to the calling
  user's service account before forwarding the request to the Grafana API.
- Token names are validated for length and basic shape before being forwarded to Grafana.
- The per-user service account naming convention (`user:<login>`) ensures tokens cannot leak
  across users.
