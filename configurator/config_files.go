package configurator

import (
	"fmt"
	"os"
	"sort"
	"time"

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
	// ExpiresAt is when the credential stops working. Nil means PERMANENT,
	// which is the documented meaning of an absent expiry, so a credential
	// stored before this field existed keeps working untouched. The CLI writes
	// it and uses it to warn before a credential dies.
	ExpiresAt *time.Time `yaml:"expiresAt,omitempty" json:"expiresAt,omitempty"`

	// Extra carries every key this struct does not model, so a read-modify-write
	// round trip preserves them.
	//
	// ⚠️ THIS IS NOT DEFENSIVE PROGRAMMING, IT IS A FIX FOR A MEASURED BUG.
	// SetAccountCredentials re-reads the whole file and writes it back, so any
	// field absent from these structs was silently deleted from EVERY profile,
	// including ones the caller never named. Found 2026-08-07 the same hour the
	// writer was added: a desktop sign-in erased `expiresAt` for every profile
	// and with it the CLI's expiry warning.
	//
	// ⚠️ Modelling `expiresAt` alone would have fixed one field and left the
	// class. The next field anyone adds to the CLI would be eaten the same way,
	// and nothing would fail: the data simply stops being there.
	Extra map[string]any `yaml:",inline" json:"-"`
}

// ProfileCredentials holds the credentials for a single profile.
type ProfileCredentials struct {
	Global  *AccountCredentials `yaml:"global,omitempty"`
	Current *AccountCredentials `yaml:"current,omitempty"`
	// Unmodelled slots survive a round trip. Same reason as AccountCredentials.Extra.
	Extra map[string]any `yaml:",inline" json:"-"`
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

// Profile is one named profile as it appears in settings.yml.
type Profile struct {
	// Name is the key under `profiles:`.
	Name string
	// Region is the profile's configured region, or "" when it sets none.
	Region string
}

// ListProfiles returns every profile configured in the file, sorted by name.
//
// Named ListProfiles rather than Profiles because SettingsFile.Profiles is
// already the underlying map field, and Go forbids a method sharing a field's
// name.
//
// ⚠️ AN EMPTY RESULT DOES NOT MEAN "no profiles". It means none are written
// down, and a caller in that state is still signing as DefaultProfile, because
// ResolveProfile falls back to it and LoadSettingsFile treats a missing file as
// empty rather than as an error. A UI listing profiles must therefore union
// this with DefaultProfile before rendering, or a machine with no settings.yml
// shows an empty picker while the process is quite happily using "default".
//
// Sorted because Go map iteration is randomised: an unsorted result reorders a
// picker between launches and reads as a bug.
func (f *SettingsFile) ListProfiles() []Profile {
	if f == nil {
		return nil
	}
	out := make([]Profile, 0, len(f.Profiles))
	for name, p := range f.Profiles {
		region := ""
		if p != nil {
			region = p.Region
		}
		out = append(out, Profile{Name: name, Region: region})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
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
