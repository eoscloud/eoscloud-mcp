package client

// Environment variable names. These match eosctl's, so a shell that exports
// them configures both tools identically.
const (
	EnvNameBaseDomain     = "EOS_BASE_DOMAIN"
	EnvNameServiceBaseURL = "EOS_SERVICE_BASE_URL"
	EnvNameTokenStoreDir  = "EOS_TOKEN_STORE_DIR"
	EnvNameClientID       = "EOS_CLIENT_ID"
	EnvNameClientSecret   = "EOS_CLIENT_SECRET"
)

// Feature-flag environment variable names; see features.go.
const (
	EnvNameFeatureLoadBalancers   = "EOS_MCP_FEATURE_LOAD_BALANCERS"
	EnvNameFeatureNetworkPeerings = "EOS_MCP_FEATURE_NETWORK_PEERINGS"
)

// Viper keys, which double as the keys in config.yaml.
const (
	ViperKeyBaseDomain     = "basedomain"
	ViperKeyServiceBaseURL = "servicebaseurl"
	ViperKeyTokenStoreDir  = "tokenstore"
	ViperKeyClientID       = "clientid"
	ViperKeyClientSecret   = "clientsecret"

	ViperKeyFeatureLoadBalancers   = "feature.loadbalancers"
	ViperKeyFeatureNetworkPeerings = "feature.networkpeerings"
)
