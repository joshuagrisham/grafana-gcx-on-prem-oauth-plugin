package plugin

import (
	"os"
	"strconv"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

// serviceAccountPrefix is prepended to a user's login when provisioning their
// per-user Service Account. All discovery and cleanup logic in the plugin
// filters on this prefix, so do not change it without considering the impact
// on existing installations.
const serviceAccountPrefix = "user:"

// Defaults for configurable behavior. All can be overridden by environment
// variables in the form GF_PLUGIN_<PLUGIN_ID>_<NAME>.
const (
	defaultRequestTimeout        = "30s"
	defaultBackendInsecureTLS    = false
	defaultTokenMaxSecondsToLive = "2592000" // 30 days
	defaultTokenCleanupGrace     = "72h"
	defaultMaxTokensPerUser      = "20"
	defaultCleanupInterval       = "1h"

	// Hard cap on the length of a user-supplied token name. Grafana itself
	// accepts very long names but unbounded user input could lead to undesired
	// behavior.
	maxTokenNameLength = 256
)

// The settings below read environment variables by their full literal name:
// Grafana's plugin validator only accepts names that it can check statically.

// envInt64 parses the result of os.LookupEnv(name), or returns def if the
// variable is unset or invalid.
func envInt64(name, value string, ok bool, def int64) int64 {
	if !ok {
		return def
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		backend.Logger.Warn("Invalid env var value, using default", "name", name, "default", def, "error", err)
		return def
	}
	return parsed
}

// envDuration parses the result of os.LookupEnv(name), or returns def if the
// variable is unset or invalid.
func envDuration(name, value string, ok bool, def time.Duration) time.Duration {
	if !ok {
		return def
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		backend.Logger.Warn("Invalid env var value, using default", "name", name, "default", def, "error", err)
		return def
	}
	return parsed
}

// maxTokenTTL returns the maximum seconds-to-live a token created by this
// plugin is allowed to have.
func (a *App) maxTokenTTL() int64 {
	defaultValue, _ := strconv.ParseInt(defaultTokenMaxSecondsToLive, 10, 64)
	value, ok := os.LookupEnv("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_TOKEN_MAX_SECONDS_TO_LIVE")
	return envInt64("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_TOKEN_MAX_SECONDS_TO_LIVE", value, ok, defaultValue)
}

// tokenCleanupGracePeriod is how long an expired token is kept around before
// the background cleanup process deletes it.
func (a *App) tokenCleanupGracePeriod() time.Duration {
	defaultValue, _ := time.ParseDuration(defaultTokenCleanupGrace)
	value, ok := os.LookupEnv("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_TOKEN_CLEANUP_GRACE_PERIOD")
	return envDuration("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_TOKEN_CLEANUP_GRACE_PERIOD", value, ok, defaultValue)
}

// maxTokensPerUser is the maximum number of (live) tokens a single user is
// allowed to hold concurrently.
func (a *App) maxTokensPerUser() int64 {
	defaultValue, _ := strconv.ParseInt(defaultMaxTokensPerUser, 10, 64)
	value, ok := os.LookupEnv("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_MAX_TOKENS_PER_USER")
	return envInt64("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_MAX_TOKENS_PER_USER", value, ok, defaultValue)
}

// cleanupInterval is how often the background cleanup process runs.
func (a *App) cleanupInterval() time.Duration {
	defaultValue, _ := time.ParseDuration(defaultCleanupInterval)
	value, ok := os.LookupEnv("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_CLEANUP_INTERVAL")
	return envDuration("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_CLEANUP_INTERVAL", value, ok, defaultValue)
}

// requestTimeout is the per-request timeout applied to all outbound Grafana
// API calls made by this plugin.
func (a *App) requestTimeout() time.Duration {
	defaultValue, _ := time.ParseDuration(defaultRequestTimeout)
	value, ok := os.LookupEnv("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_REQUEST_TIMEOUT")
	return envDuration("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_REQUEST_TIMEOUT", value, ok, defaultValue)
}

// backendUrl returns the URL of the Grafana API that this backend plugin should
// use for all API requests. Defaults to the AppURL from the Grafana config, but
// can be overridden by env var.
func (a *App) backendUrl() string {
	if value, ok := os.LookupEnv("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_BACKEND_URL"); ok {
		return value
	}
	defaultValue, _ := a.grafanaCfg.AppURL()
	return defaultValue
}

// backendInsecureTLS returns whether the backend should use insecure TLS
// (skip certificate verification).
func (a *App) backendInsecureTLS() bool {
	value, ok := os.LookupEnv("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_BACKEND_INSECURE_TLS")
	if !ok {
		return defaultBackendInsecureTLS
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		backend.Logger.Warn("Invalid env var value, using default", "name", "GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_BACKEND_INSECURE_TLS", "default", defaultBackendInsecureTLS, "error", err)
		return defaultBackendInsecureTLS
	}
	return parsed
}

// backendBasicAuth returns the configured basic-auth credentials, if any.
func (a *App) backendBasicAuth() (username, password string, ok bool) {
	username, uok := os.LookupEnv("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_BACKEND_USERNAME")
	password, pok := os.LookupEnv("GF_PLUGIN_JOSHUAGRISHAM_GCXONPREMOAUTH_APP_BACKEND_PASSWORD")
	if !uok || !pok || username == "" || password == "" {
		return "", "", false
	}
	return username, password, true
}
