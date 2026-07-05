package configurator

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// AccountScope selects which account slot of a profile's credentials to use.
type AccountScope int

const (
	// AccountAuto uses the current account if present, otherwise the global account.
	AccountAuto AccountScope = iota
	// AccountGlobal uses the profile's global account.
	AccountGlobal
	// AccountCurrent uses the profile's current (switched) account.
	AccountCurrent
)

// AccountCredentials is a key/secret pair stored for a profile account.
type AccountCredentials struct {
	AccessKeyID     string `yaml:"accessKeyID" json:"accessKeyID"`
	SecretAccessKey string `yaml:"secretAccessKey" json:"secretAccessKey"`
}

// ProfileCredentials holds the credentials for a single profile.
type ProfileCredentials struct {
	Global  *AccountCredentials `yaml:"global,omitempty"`
	Current *AccountCredentials `yaml:"current,omitempty"`
}

// CredentialsFile is the parsed shape of $HOME/.deployport/credentials.yml.
type CredentialsFile struct {
	Profiles map[string]*ProfileCredentials `yaml:"profiles"`
}

// Account returns the credentials for the given profile and scope,
// or nil if the profile or the selected account is not present.
func (f *CredentialsFile) Account(profile string, scope AccountScope) *AccountCredentials {
	if f == nil {
		return nil
	}
	p := f.Profiles[profile]
	if p == nil {
		return nil
	}
	switch scope {
	case AccountGlobal:
		return p.Global
	case AccountCurrent:
		return p.Current
	default: // AccountAuto
		if p.Current != nil {
			return p.Current
		}
		return p.Global
	}
}

// EndpointConfig is a per-service endpoint override.
type EndpointConfig struct {
	URL string `yaml:"url,omitempty"`
}

// ServiceSettings is the settings block for a single service within a profile.
type ServiceSettings struct {
	Endpoint EndpointConfig `yaml:"endpoint,omitempty"`
}

// ProfileSettings holds the settings for a single profile.
type ProfileSettings struct {
	Region   string                      `yaml:"region,omitempty"`
	Services map[string]*ServiceSettings `yaml:"services,omitempty"`
}

// SettingsFile is the parsed shape of $HOME/.deployport/settings.yml.
type SettingsFile struct {
	Profiles map[string]*ProfileSettings `yaml:"profiles"`
}

// Region returns the region configured for the given profile, or "" if unset.
func (f *SettingsFile) Region(profile string) string {
	if f == nil {
		return ""
	}
	p := f.Profiles[profile]
	if p == nil {
		return ""
	}
	return p.Region
}

// EndpointOverride returns the endpoint URL override configured for the given
// profile and service, or "" if none is set. The service key matches the
// service name as written in settings.yml (e.g. "iam", "binara").
func (f *SettingsFile) EndpointOverride(profile, service string) string {
	if f == nil {
		return ""
	}
	p := f.Profiles[profile]
	if p == nil {
		return ""
	}
	s := p.Services[service]
	if s == nil {
		return ""
	}
	return s.Endpoint.URL
}

// ResolveProfile resolves the active profile name: the explicit value wins,
// then EnvProfile (DEPLOYPORT_PROFILE), then DefaultProfile.
func ResolveProfile(explicit string) string {
	if explicit != "" {
		return explicit
	}
	if v := os.Getenv(EnvProfile); v != "" {
		return v
	}
	return DefaultProfile
}

// LoadCredentialsFile reads and parses the credentials file at path
// (passed through os.ExpandEnv). A missing file yields an empty, non-nil file.
func LoadCredentialsFile(path string) (*CredentialsFile, error) {
	f := &CredentialsFile{Profiles: map[string]*ProfileCredentials{}}
	data, err := os.ReadFile(os.ExpandEnv(path))
	if err != nil {
		if os.IsNotExist(err) {
			return f, nil
		}
		return nil, fmt.Errorf("failed to read credentials file: %w", err)
	}
	if err := yaml.Unmarshal(data, f); err != nil {
		return nil, fmt.Errorf("failed to parse credentials file: %w", err)
	}
	return f, nil
}

// LoadSettingsFile reads and parses the settings file at path
// (passed through os.ExpandEnv). A missing file yields an empty, non-nil file.
func LoadSettingsFile(path string) (*SettingsFile, error) {
	f := &SettingsFile{Profiles: map[string]*ProfileSettings{}}
	data, err := os.ReadFile(os.ExpandEnv(path))
	if err != nil {
		if os.IsNotExist(err) {
			return f, nil
		}
		return nil, fmt.Errorf("failed to read settings file: %w", err)
	}
	if err := yaml.Unmarshal(data, f); err != nil {
		return nil, fmt.Errorf("failed to parse settings file: %w", err)
	}
	return f, nil
}
