package configurator

import (
	"os"

	"go.deployport.com/api-services-corelib/configurator/signingv1"
	sdk "go.deployport.com/specular-runtime/client"
)

// DefaultClientOptions returns the default options for the client
func DefaultClientOptions(options ...sdk.Option) (sdk.Options, error) {
	var c Config
	if err := sdk.ApplyOptions(&c, options...); err != nil {
		return nil, err
	}
	if err := c.LoadDefaults(); err != nil {
		return nil, err
	}
	opts := make(sdk.Options, 0, 2)
	if c.Region != "" {
		opts = append(
			opts,
			sdk.WithOnSubmission(NewOnSubmissionForRegionOnly(
				c.Region,
			)),
		)
	}
	if c.IsComplete() {
		opts = append(
			opts,
			sdk.WithOnSubmission(NewOnSubmissionForCredentials(
				*c.Credentials,
				c.Region,
			)),
		)
	}
	return opts, nil
}

// Config is the configuration for the client
type Config struct {
	Credentials *signingv1.Credentials
	Region      string
	// Profile is the profile name used when resolving credentials and region
	// from the default config files. Empty means resolve via EnvProfile/DefaultProfile.
	Profile string
	// AccountScope selects which account slot of the profile's credentials to use.
	AccountScope AccountScope
	// Anonymous disables credential auto-loading from the environment and files.
	// Explicitly-set credentials are still honored.
	Anonymous bool
	// CredentialsFilePath overrides the credentials file path. Empty uses DefaultCredentialsFilePath.
	CredentialsFilePath string
	// SettingsFilePath overrides the settings file path. Empty uses DefaultSettingsFilePath.
	SettingsFilePath string
}

// IsComplete checks if the configuration is complete
func (c *Config) IsComplete() bool {
	if c.Credentials.IsEmpty() {
		return false
	}
	if c.Region == "" {
		return false
	}
	return true
}

// LoadFromEnv loads the configuration from the environment variables
// DEPLOYPORT_ACCESS_KEY_ID, DEPLOYPORT_SECRET_ACCESS_KEY and DEPLOYPORT_REGION
func (c *Config) LoadFromEnv() {
	if c.Credentials == nil && !c.Anonymous {
		tempCreds := signingv1.Credentials{}
		if keyID := os.Getenv(EnvAccessKeyID); keyID != "" {
			tempCreds.KeyID = keyID
		}
		if secret := os.Getenv(EnvSecretAccessKey); secret != "" {
			tempCreds.Secret = secret
		}
		if !tempCreds.IsEmpty() {
			c.Credentials = &tempCreds
		}
	}
	if c.Region == "" {
		if region := os.Getenv(EnvRegion); region != "" {
			c.Region = region
		}
	}
}

// LoadDefaults resolves configuration using the full default chain, filling
// only values not already set explicitly: environment variables, then the
// default config files for the resolved profile, then DefaultRegion as a last
// resort. Explicit options always win.
func (c *Config) LoadDefaults() error {
	c.LoadFromEnv()
	if err := c.loadFromFiles(); err != nil {
		return err
	}
	if c.Region == "" {
		c.Region = DefaultRegion
	}
	return nil
}

// loadFromFiles fills credentials and region from the default config files for
// the resolved profile, only when they are not already set. Missing files are
// ignored; malformed files return an error.
func (c *Config) loadFromFiles() error {
	profile := ResolveProfile(c.Profile)
	credsPath := c.CredentialsFilePath
	if credsPath == "" {
		credsPath = DefaultCredentialsFilePath
	}
	settingsPath := c.SettingsFilePath
	if settingsPath == "" {
		settingsPath = DefaultSettingsFilePath
	}
	if c.Credentials == nil && !c.Anonymous {
		credsFile, err := LoadCredentialsFile(credsPath)
		if err != nil {
			return err
		}
		if acc := credsFile.Account(profile, c.AccountScope); acc != nil && acc.AccessKeyID != "" {
			c.Credentials = &signingv1.Credentials{
				KeyID:  acc.AccessKeyID,
				Secret: acc.SecretAccessKey,
			}
		}
	}
	if c.Region == "" {
		settingsFile, err := LoadSettingsFile(settingsPath)
		if err != nil {
			return err
		}
		if r := settingsFile.Region(profile); r != "" {
			c.Region = r
		}
	}
	return nil
}

// WithCredentials sets the credentials
func WithCredentials(creds signingv1.Credentials) sdk.OptionFunc {
	return func(o any) error {
		c, ok := o.(*Config)
		if !ok {
			return nil
		}
		c.Credentials = &creds
		return nil
	}
}

// WithRegion sets the region
func WithRegion(region string) sdk.OptionFunc {
	return func(o any) error {
		c, ok := o.(*Config)
		if !ok {
			return nil
		}
		c.Region = region
		return nil
	}
}

// WithProfile sets the profile name used when resolving credentials and region
// from the default config files.
func WithProfile(profile string) sdk.OptionFunc {
	return func(o any) error {
		c, ok := o.(*Config)
		if !ok {
			return nil
		}
		c.Profile = profile
		return nil
	}
}

// WithAccountScope selects which account slot of the profile's credentials to use.
func WithAccountScope(scope AccountScope) sdk.OptionFunc {
	return func(o any) error {
		c, ok := o.(*Config)
		if !ok {
			return nil
		}
		c.AccountScope = scope
		return nil
	}
}

// WithAnonymous disables credential auto-loading from the environment and files,
// producing a client that does not sign requests unless credentials are set explicitly.
func WithAnonymous() sdk.OptionFunc {
	return func(o any) error {
		c, ok := o.(*Config)
		if !ok {
			return nil
		}
		c.Anonymous = true
		return nil
	}
}

// WithCredentialsFilePath overrides the path of the credentials file used for
// default credential resolution.
func WithCredentialsFilePath(path string) sdk.OptionFunc {
	return func(o any) error {
		c, ok := o.(*Config)
		if !ok {
			return nil
		}
		c.CredentialsFilePath = path
		return nil
	}
}

// WithSettingsFilePath overrides the path of the settings file used for
// default region resolution.
func WithSettingsFilePath(path string) sdk.OptionFunc {
	return func(o any) error {
		c, ok := o.(*Config)
		if !ok {
			return nil
		}
		c.SettingsFilePath = path
		return nil
	}
}

// LoadDefaultConfig resolves a full Config from the given options plus the
// environment and default config files (the full default chain). Explicit
// options always win over environment and file values.
func LoadDefaultConfig(options ...sdk.Option) (*Config, error) {
	var c Config
	if err := sdk.ApplyOptions(&c, options...); err != nil {
		return nil, err
	}
	if err := c.LoadDefaults(); err != nil {
		return nil, err
	}
	return &c, nil
}
