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

// Viper keys, which double as the keys in config.yaml.
const (
	ViperKeyBaseDomain     = "basedomain"
	ViperKeyServiceBaseURL = "servicebaseurl"
	ViperKeyTokenStoreDir  = "tokenstore"
	ViperKeyClientID       = "clientid"
	ViperKeyClientSecret   = "clientsecret"
)
