package client

import (
	"fmt"
	"io"
	"os"
)

// deprecatedEnvPair maps a deprecated EOSCTL_* environment variable to its
// current EOS_* counterpart.
//
// eoscloud-mcp never read the EOSCTL_* names itself, but it shares its
// configuration and token cache with eosctl, which does. Without this shim a
// shell that still exports EOSCTL_TOKEN_STORE_DIR would send the two tools to
// different token directories.
type deprecatedEnvPair struct {
	old     string
	current string
}

var deprecatedEnvPairs = []deprecatedEnvPair{
	{old: "EOSCTL_TOKEN_STORE_DIR", current: EnvNameTokenStoreDir},
	{old: "EOSCTL_CLIENT_ID", current: EnvNameClientID},
	{old: "EOSCTL_CLIENT_SECRET", current: EnvNameClientSecret},
	{old: "EOSCTL_SERVICE_BASE_URL", current: EnvNameServiceBaseURL},
}

// migrateDeprecatedEnv consumes deprecated EOSCTL_* environment variables and,
// where the corresponding EOS_* variable is unset, promotes the deprecated
// value to its current name. A deprecation warning is written to warn for
// every deprecated variable encountered.
func migrateDeprecatedEnv(warn io.Writer) {
	for _, p := range deprecatedEnvPairs {
		oldValue, ok := os.LookupEnv(p.old)
		if !ok {
			continue
		}
		if _, currentSet := os.LookupEnv(p.current); currentSet {
			_, _ = fmt.Fprintf(warn, "warning: %s is deprecated; %s is also set and takes precedence — unset %s to silence this warning\n", p.old, p.current, p.old)
			continue
		}
		if err := os.Setenv(p.current, oldValue); err != nil {
			_, _ = fmt.Fprintf(warn, "warning: failed to migrate %s to %s: %v\n", p.old, p.current, err)
			continue
		}
		_, _ = fmt.Fprintf(warn, "warning: %s is deprecated; use %s instead\n", p.old, p.current)
	}
}

// removedEnvVars are variables that are no longer honored at all. They are
// reported rather than silently ignored: a user who still sets one would
// otherwise see the server quietly read a different configuration file than
// the one they asked for.
var removedEnvVars = []string{"EOS_MCP_CONFIG", "EOS_CONFIG", "EOSCTL_CONFIG"}

// warnRemovedEnv reports any removed variable that is still set.
func warnRemovedEnv(warn io.Writer) {
	for _, name := range removedEnvVars {
		if _, ok := os.LookupEnv(name); !ok {
			continue
		}
		_, _ = fmt.Fprintf(warn,
			"warning: %s is no longer supported and is ignored; set XDG_CONFIG_HOME to choose the configuration directory\n",
			name,
		)
	}
}

// MigrateDeprecatedEnv applies the EOSCTL_* → EOS_* shim and reports removed
// variables. Called from SetupConfig before environment bindings are
// evaluated.
func MigrateDeprecatedEnv(warn io.Writer) {
	migrateDeprecatedEnv(warn)
	warnRemovedEnv(warn)
}
