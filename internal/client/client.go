package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"strings"

	"github.com/spf13/viper"
	"go.eoscloud.io/eoscloud-mcp/internal/paths"
	"go.eoscloud.io/go-eoscloud/eoscloud"
	"go.eoscloud.io/go-eoscloud/pkg/api"
	"go.eoscloud.io/go-eoscloud/pkg/auth"
)

const (
	DefaultClientID   = auth.DefaultClientID
	DefaultServiceURL = api.BaseURLPattern
	DefaultBaseDomain = "eoscloud.io"

	UserAgentName = "eoscloud-mcp"

	KeyRingServiceNameClientCredentialsFlow = "eosctl-client-credentials-flow"
	KeyRingServiceNameDeviceFlow            = "eosctl-device-flow"
)

// DeriveServiceBaseURL returns the service base URL. If servicebaseurl is set
// explicitly (non-empty and different from the default pattern derived purely
// from the default domain), that value is returned as-is to preserve backwards
// compatibility with EOS_SERVICE_BASE_URL users. Otherwise the URL is
// derived from the configured basedomain.
func DeriveServiceBaseURL() string {
	explicit := viper.GetString(ViperKeyServiceBaseURL)
	if explicit != "" && explicit != api.BaseURLPattern {
		return explicit
	}
	return fmt.Sprintf("https://{service}.%s", viper.GetString(ViperKeyBaseDomain))
}

// MustBindEnv binds a Viper key to an environment variable, calling
// log.Fatal on error (only possible via a programming mistake).
func MustBindEnv(key, envVar string) {
	if err := viper.BindEnv(key, envVar); err != nil {
		log.Fatal(err)
	}
}

// bindEnvVars binds all known environment variables to their Viper keys.
func bindEnvVars() {
	MustBindEnv(ViperKeyServiceBaseURL, EnvNameServiceBaseURL)
	MustBindEnv(ViperKeyClientID, EnvNameClientID)
	MustBindEnv(ViperKeyClientSecret, EnvNameClientSecret)
	MustBindEnv(ViperKeyTokenStoreDir, EnvNameTokenStoreDir)
	MustBindEnv(ViperKeyBaseDomain, EnvNameBaseDomain)
	MustBindEnv(ViperKeyFeatureLoadBalancers, EnvNameFeatureLoadBalancers)
	MustBindEnv(ViperKeyFeatureNetworkPeerings, EnvNameFeatureNetworkPeerings)
}

// resolveConfigFile points viper at the configuration search path. Viper reads
// the first match, so the order returned by paths.SearchDirs is the precedence
// order. Nothing is created here — the directory is only made when there is
// something to write.
func resolveConfigFile() {
	viper.SetConfigName(paths.ConfigName)
	viper.SetConfigType(paths.ConfigType)

	searchDirs, err := paths.SearchDirs()
	if err != nil {
		log.Fatal(err)
	}
	for _, dir := range searchDirs {
		viper.AddConfigPath(dir)
	}
}

// readConfigIfExists loads the resolved file, tolerating its absence.
//
// Unlike eosctl, a malformed file is reported but not fatal: this is a
// long-running stdio server, and defaults plus environment variables are
// usually enough to keep serving. The warning goes to warn, never to stdout,
// which carries the MCP protocol stream.
func readConfigIfExists(warn io.Writer) {
	err := viper.ReadInConfig()
	if err == nil {
		return
	}

	// Having no config file at all is the normal first-run case. Which error
	// reports it depends on whether the search directories exist, so both are
	// tolerated.
	if _, ok := errors.AsType[viper.ConfigFileNotFoundError](err); ok {
		return
	}
	if errors.Is(err, fs.ErrNotExist) {
		return
	}

	_, _ = fmt.Fprintf(warn, "warning: ignoring unreadable configuration file: %v\n", err)
}

// SetupConfig initialises Viper. The configuration file is resolved from the
// XDG base directories, first match winning:
//
//  1. $XDG_CONFIG_HOME/eoscloud-mcp/config.yaml — the server's own file, and
//     the only one it ever writes.
//  2. $XDG_CONFIG_HOME/eosctl/config.yaml — read-only fallback, so an existing
//     eosctl user works out of the box.
//  3. The same two directories under each $XDG_CONFIG_DIRS entry, for
//     system-wide defaults.
//
// Individual EOS_* environment variables override whatever the resolved file
// contains, and defaults apply when nothing else does.
func SetupConfig() {
	viper.SetDefault(ViperKeyClientID, DefaultClientID)
	viper.SetDefault(ViperKeyBaseDomain, DefaultBaseDomain)
	viper.SetDefault(ViperKeyTokenStoreDir, paths.DefaultTokenStoreDir())

	// Warnings go to stderr: stdout is the MCP protocol stream.
	MigrateDeprecatedEnv(os.Stderr)
	bindEnvVars()

	paths.MigrateLegacyPaths(os.Stderr)

	resolveConfigFile()
	readConfigIfExists(os.Stderr)

	SetupFeatureFlags()
}

// NewEosClient constructs an eoscloud.Client using configuration from Viper.
// It uses the device flow (with interactive browser login) by default, or the
// client credentials flow when a non-default client ID and secret are configured.
// version is reported to the API in the User-Agent header.
func NewEosClient(ctx context.Context, version string) (*eoscloud.Client, error) {
	// realm and organization are extracted from the JWT post-login by go-eoscloud.
	serviceBaseURL := DeriveServiceBaseURL()
	clientID := viper.GetString(ViperKeyClientID)
	clientSecret := viper.GetString(ViperKeyClientSecret)

	// Normally set as a viper default by SetupConfig; resolved again here so
	// that callers which construct a client without it still land in the
	// shared token directory rather than the library's platform-native one.
	tokenStoreDir := viper.GetString(ViperKeyTokenStoreDir)
	if tokenStoreDir == "" {
		tokenStoreDir = paths.DefaultTokenStoreDir()
	}

	options := []api.Option{}
	if serviceBaseURL != "" {
		options = append(options, api.WithBaseURL(serviceBaseURL))
	}

	// Derive authBaseURL from serviceBaseURL (no explicit authbaseurl config).
	authBaseURL := strings.ReplaceAll(serviceBaseURL, "{service}", "auth")

	// If clientSecret is set and clientID is not the default, use the client credentials flow.
	if clientSecret != "" && clientID != DefaultClientID {
		credentialFlowOptions := []auth.ClientCredentialsConfigOption{
			auth.WithClientCredentialsKeyringServiceName(KeyRingServiceNameClientCredentialsFlow),
			auth.WithClientCredentialsAuthBaseURL(authBaseURL),
			auth.WithClientCredentialsFallbackTokenStoreDir(tokenStoreDir),
		}
		options = append(options,
			api.WithClientCredentialsFlow(ctx, clientID, clientSecret, credentialFlowOptions...),
		)
	} else {
		deviceFlowOptions := []auth.DeviceFlowConfigOption{
			auth.WithDeviceFlowClientID(clientID),
			auth.WithDeviceFlowKeyringServiceName(KeyRingServiceNameDeviceFlow),
			auth.WithDeviceFlowAuthBaseURL(authBaseURL),
			auth.WithDeviceFlowFallbackTokenStoreDir(tokenStoreDir),
		}
		options = append(options,
			api.WithDeviceFlow(ctx, deviceFlowOptions...),
		)
	}

	userAgent, err := api.WithUserAgent(UserAgentName, version)
	if err != nil {
		return nil, fmt.Errorf("creating EOS client: %w", err)
	}
	options = append(options, userAgent)

	client := eoscloud.NewClient(options...)
	return client, nil
}
