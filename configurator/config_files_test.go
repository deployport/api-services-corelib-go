package configurator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.deployport.com/api-services-corelib/configurator/metadata"
	"go.deployport.com/api-services-corelib/configurator/signingv1"
	"gopkg.in/yaml.v3"
)

func parseCredentials(s string) (*CredentialsFile, error) {
	f := &CredentialsFile{}
	return f, yaml.Unmarshal([]byte(s), f)
}

func parseSettings(s string) (*SettingsFile, error) {
	f := &SettingsFile{}
	return f, yaml.Unmarshal([]byte(s), f)
}

func signingCreds(keyID, secret string) signingv1.Credentials {
	return signingv1.Credentials{KeyID: keyID, Secret: secret}
}

const sampleCredentialsYAML = `profiles:
  default:
    current:
      accessKeyID: AKcurrent
      secretAccessKey: SKcurrent
    global:
      accessKeyID: AKglobal
      secretAccessKey: SKglobal
`

const sampleSettingsYAML = `profiles:
  default:
    region: ljnyc
    services:
      iam: {}
      binara:
        endpoint:
          url: https://ljb.deployport.io
`

// writeConfigFiles writes credentials.yml and settings.yml under tmp/.deployport
// and points HOME at tmp so DefaultCredentialsFilePath/DefaultSettingsFilePath resolve there.
// It also clears the DEPLOYPORT_* env vars so tests start from a known state.
func writeConfigFiles(t *testing.T, cred, settings string) {
	t.Helper()
	tmp := t.TempDir()
	dir := filepath.Join(tmp, ".deployport")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	if cred != "" {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "credentials.yml"), []byte(cred), 0o644))
	}
	if settings != "" {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "settings.yml"), []byte(settings), 0o644))
	}
	t.Setenv("HOME", tmp)
	t.Setenv(EnvAccessKeyID, "")
	t.Setenv(EnvSecretAccessKey, "")
	t.Setenv(EnvRegion, "")
	t.Setenv(EnvProfile, "")
}

func TestResolveProfile(t *testing.T) {
	t.Setenv(EnvProfile, "")
	assert.Equal(t, "explicit", ResolveProfile("explicit"), "explicit wins")
	assert.Equal(t, DefaultProfile, ResolveProfile(""), "falls back to default")
	t.Setenv(EnvProfile, "from-env")
	assert.Equal(t, "from-env", ResolveProfile(""), "env used when no explicit")
	assert.Equal(t, "explicit", ResolveProfile("explicit"), "explicit still wins over env")
}

func TestCredentialsFileAccount(t *testing.T) {
	f, err := parseCredentials(sampleCredentialsYAML)
	require.NoError(t, err)

	assert.Equal(t, "AKcurrent", f.Account("default", AccountAuto).AccessKeyID, "auto prefers current")
	assert.Equal(t, "AKcurrent", f.Account("default", AccountCurrent).AccessKeyID)
	assert.Equal(t, "AKglobal", f.Account("default", AccountGlobal).AccessKeyID)
	assert.Nil(t, f.Account("missing", AccountAuto), "unknown profile -> nil")

	// auto falls back to global when current is absent
	globalOnly, err := parseCredentials("profiles:\n  default:\n    global:\n      accessKeyID: G\n      secretAccessKey: S\n")
	require.NoError(t, err)
	assert.Equal(t, "G", globalOnly.Account("default", AccountAuto).AccessKeyID)
}

func TestSettingsFileHelpers(t *testing.T) {
	f, err := parseSettings(sampleSettingsYAML)
	require.NoError(t, err)

	assert.Equal(t, "ljnyc", f.Region("default"))
	assert.Equal(t, "", f.Region("missing"))
	assert.Equal(t, "https://ljb.deployport.io", f.EndpointOverride("default", "binara"))
	assert.Equal(t, "", f.EndpointOverride("default", "iam"), "service present but no override")
	assert.Equal(t, "", f.EndpointOverride("default", "unknown-service"))
	assert.Equal(t, "", f.EndpointOverride("missing", "binara"))
}

func TestLoadDefaultsFromFiles(t *testing.T) {
	writeConfigFiles(t, sampleCredentialsYAML, sampleSettingsYAML)
	var c Config
	require.NoError(t, c.LoadDefaults())
	require.NotNil(t, c.Credentials)
	assert.Equal(t, "AKcurrent", c.Credentials.KeyID, "auto scope -> current")
	assert.Equal(t, "SKcurrent", c.Credentials.Secret)
	assert.Equal(t, "ljnyc", c.Region, "region from settings file")
}

func TestLoadDefaultsAccountScopeGlobal(t *testing.T) {
	writeConfigFiles(t, sampleCredentialsYAML, sampleSettingsYAML)
	c := Config{AccountScope: AccountGlobal}
	require.NoError(t, c.LoadDefaults())
	require.NotNil(t, c.Credentials)
	assert.Equal(t, "AKglobal", c.Credentials.KeyID)
}

func TestLoadDefaultsEnvOverridesFile(t *testing.T) {
	writeConfigFiles(t, sampleCredentialsYAML, sampleSettingsYAML)
	t.Setenv(EnvAccessKeyID, "AKenv")
	t.Setenv(EnvSecretAccessKey, "SKenv")
	t.Setenv(EnvRegion, "us-env-1")
	var c Config
	require.NoError(t, c.LoadDefaults())
	require.NotNil(t, c.Credentials)
	assert.Equal(t, "AKenv", c.Credentials.KeyID, "env wins over file")
	assert.Equal(t, "us-env-1", c.Region, "env region wins over file")
}

func TestLoadDefaultsExplicitWins(t *testing.T) {
	writeConfigFiles(t, sampleCredentialsYAML, sampleSettingsYAML)
	t.Setenv(EnvAccessKeyID, "AKenv")
	t.Setenv(EnvSecretAccessKey, "SKenv")
	t.Setenv(EnvRegion, "us-env-1")
	c, err := LoadDefaultConfig(
		WithCredentials(signingCreds("AKexplicit", "SKexplicit")),
		WithRegion("explicit-region"),
	)
	require.NoError(t, err)
	assert.Equal(t, "AKexplicit", c.Credentials.KeyID, "explicit wins over env and file")
	assert.Equal(t, "explicit-region", c.Region)
}

func TestLoadDefaultsRegionDefault(t *testing.T) {
	writeConfigFiles(t, "", "") // no files
	t.Setenv(metadata.EnvDisabled, "true")
	var c Config
	require.NoError(t, c.LoadDefaults())
	assert.Equal(t, DefaultRegion, c.Region, "no source -> DefaultRegion")
	assert.Nil(t, c.Credentials, "no creds anywhere -> nil")
}

func TestLoadDefaultsCustomFilePaths(t *testing.T) {
	dir := t.TempDir()
	credPath := filepath.Join(dir, "creds.yml")
	setPath := filepath.Join(dir, "sets.yml")
	require.NoError(t, os.WriteFile(credPath, []byte(sampleCredentialsYAML), 0o644))
	require.NoError(t, os.WriteFile(setPath, []byte(sampleSettingsYAML), 0o644))
	// Point HOME at an empty dir so the default paths would resolve to nothing.
	t.Setenv("HOME", t.TempDir())
	t.Setenv(EnvAccessKeyID, "")
	t.Setenv(EnvSecretAccessKey, "")
	t.Setenv(EnvRegion, "")
	t.Setenv(EnvProfile, "")
	c := Config{CredentialsFilePath: credPath, SettingsFilePath: setPath}
	require.NoError(t, c.LoadDefaults())
	require.NotNil(t, c.Credentials)
	assert.Equal(t, "AKcurrent", c.Credentials.KeyID)
	assert.Equal(t, "ljnyc", c.Region)
}

func TestLoadDefaultsAnonymous(t *testing.T) {
	writeConfigFiles(t, sampleCredentialsYAML, sampleSettingsYAML)
	t.Setenv(EnvAccessKeyID, "AKenv")
	t.Setenv(EnvSecretAccessKey, "SKenv")
	c := Config{Anonymous: true}
	require.NoError(t, c.LoadDefaults())
	assert.Nil(t, c.Credentials, "anonymous skips credential auto-loading from env and files")
	assert.Equal(t, "ljnyc", c.Region, "anonymous still resolves region")
}

func TestLoadDefaultsProfileSelection(t *testing.T) {
	cred := `profiles:
  other:
    current:
      accessKeyID: AKother
      secretAccessKey: SKother
`
	settings := `profiles:
  other:
    region: other-region
`
	writeConfigFiles(t, cred, settings)
	c := Config{Profile: "other"}
	require.NoError(t, c.LoadDefaults())
	require.NotNil(t, c.Credentials)
	assert.Equal(t, "AKother", c.Credentials.KeyID)
	assert.Equal(t, "other-region", c.Region)
}

func TestListProfiles(t *testing.T) {
	t.Run("sorted by name, region carried alongside", func(t *testing.T) {
		f, err := parseSettings(`
profiles:
  zeta:    {region: us-west-2}
  alpha:   {region: ljnyc}
  noregion: {}
`)
		require.NoError(t, err)
		got := f.ListProfiles()
		require.Equal(t, []Profile{
			{Name: "alpha", Region: "ljnyc"},
			{Name: "noregion", Region: ""},
			{Name: "zeta", Region: "us-west-2"},
		}, got)
	})

	// ⚠️ The empty result is the case a UI gets wrong. It does NOT mean "no
	// profiles": ResolveProfile still answers DefaultProfile and the process
	// signs as it, so a picker that renders this literally shows nothing while
	// the app is using "default".
	t.Run("no file means no entries, but the process still uses default", func(t *testing.T) {
		f, err := parseSettings("")
		require.NoError(t, err)
		require.Empty(t, f.ListProfiles())
		require.Equal(t, DefaultProfile, ResolveProfile(""))
	})

	t.Run("nil receiver, like its neighbours", func(t *testing.T) {
		var f *SettingsFile
		require.Nil(t, f.ListProfiles())
		require.Equal(t, "", f.Region("default"))
	})

	t.Run("a nil profile entry does not panic", func(t *testing.T) {
		f := &SettingsFile{Profiles: map[string]*ProfileSettings{"broken": nil}}
		require.Equal(t, []Profile{{Name: "broken"}}, f.ListProfiles())
	})
}
