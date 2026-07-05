package configurator

// VendorCode is the vendor code for the configurator and signing v1
const VendorCode = "dpp"

// Environment variable names used for default configuration loading.
const (
	// EnvAccessKeyID is the env var holding the access key id.
	EnvAccessKeyID = "DEPLOYPORT_ACCESS_KEY_ID"
	// EnvSecretAccessKey is the env var holding the secret access key.
	EnvSecretAccessKey = "DEPLOYPORT_SECRET_ACCESS_KEY"
	// EnvRegion is the env var holding the region.
	EnvRegion = "DEPLOYPORT_REGION"
	// EnvProfile is the env var holding the active profile name.
	EnvProfile = "DEPLOYPORT_PROFILE"
)

// Defaults used when resolving configuration from the environment and files.
const (
	// DefaultProfile is the profile name used when none is set explicitly or via EnvProfile.
	DefaultProfile = "default"
	// DefaultRegion is the region used as a last resort when none is resolved
	// from an explicit option, the environment, or the settings file.
	DefaultRegion = "us-east-2"
	// DefaultCredentialsFilePath is the default path for the credentials file.
	// It is passed through os.ExpandEnv before use.
	DefaultCredentialsFilePath = "$HOME/.deployport/credentials.yml"
	// DefaultSettingsFilePath is the default path for the settings file.
	// It is passed through os.ExpandEnv before use.
	DefaultSettingsFilePath = "$HOME/.deployport/settings.yml"
)
