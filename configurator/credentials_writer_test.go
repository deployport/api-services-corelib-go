package configurator

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func credPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), ".deployport", "credentials.yml")
}

// ⚠️ The mode is the whole point of this file. The CLI shipped 0644 and every
// machine that ever ran `deployport login` has readable access keys on disk.
func TestSaveCredentialsFileIsPrivate(t *testing.T) {
	p := credPath(t)
	require.NoError(t, SaveCredentialsFile(p, &CredentialsFile{
		Profiles: map[string]*ProfileCredentials{
			"default": {Global: &AccountCredentials{AccessKeyID: "AK", SecretAccessKey: "S"}},
		},
	}))

	fi, err := os.Stat(p)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), fi.Mode().Perm(), "credentials file must not be readable by other users")

	di, err := os.Stat(filepath.Dir(p))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), di.Mode().Perm(), "the directory must not be traversable by other users")
}

// ⚠️ A writer only fixes files it writes. Somebody already logged in may never
// trigger a write, so read paths have to repair too.
func TestRepairTightensAnExistingLooseFile(t *testing.T) {
	p := credPath(t)
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	require.NoError(t, os.WriteFile(p, []byte("profiles: {}\n"), 0o644))

	repaired, err := RepairCredentialsPermissions(p)
	require.NoError(t, err)
	require.True(t, repaired, "a 0644 file must be reported as repaired")

	fi, _ := os.Stat(p)
	require.Equal(t, os.FileMode(0o600), fi.Mode().Perm())
	di, _ := os.Stat(filepath.Dir(p))
	require.Equal(t, os.FileMode(0o700), di.Mode().Perm())

	again, err := RepairCredentialsPermissions(p)
	require.NoError(t, err)
	require.False(t, again, "repairing an already-correct file must report no change")
}

func TestRepairIsSilentWhenNothingExists(t *testing.T) {
	repaired, err := RepairCredentialsPermissions(credPath(t))
	require.NoError(t, err)
	require.False(t, repaired)
}

// ⚠️ Two programs share this file. Writing a struct held since startup would
// discard whatever the other one wrote in between.
func TestSetAccountCredentialsPreservesEverythingElse(t *testing.T) {
	p := credPath(t)
	require.NoError(t, SetAccountCredentials(p, "default", AccountGlobal,
		&AccountCredentials{AccessKeyID: "GLOBAL", SecretAccessKey: "gs"}))
	require.NoError(t, SetAccountCredentials(p, "work", AccountCurrent,
		&AccountCredentials{AccessKeyID: "WORK", SecretAccessKey: "ws"}))
	// Writing default's CURRENT must not disturb default's GLOBAL or work.
	require.NoError(t, SetAccountCredentials(p, "default", AccountCurrent,
		&AccountCredentials{AccessKeyID: "CUR", SecretAccessKey: "cs"}))

	f, err := LoadCredentialsFile(p)
	require.NoError(t, err)
	require.Equal(t, "GLOBAL", f.Account("default", AccountGlobal).AccessKeyID)
	require.Equal(t, "CUR", f.Account("default", AccountCurrent).AccessKeyID)
	require.Equal(t, "WORK", f.Account("work", AccountCurrent).AccessKeyID)
	// AccountAuto prefers current, which is the read behaviour this must not break.
	require.Equal(t, "CUR", f.Account("default", AccountAuto).AccessKeyID)
}

// AccountAuto means "current, else global" on READ and cannot name a slot to
// write. Accepting it would silently pick one.
func TestSetAccountCredentialsRefusesAuto(t *testing.T) {
	require.Error(t, SetAccountCredentials(credPath(t), "default", AccountAuto, &AccountCredentials{}))
	require.Error(t, SetAccountCredentials(credPath(t), "", AccountGlobal, &AccountCredentials{}))
}

// The temp file must never survive, or the directory fills with secrets.
func TestNoTempFileIsLeftBehind(t *testing.T) {
	p := credPath(t)
	require.NoError(t, SetAccountCredentials(p, "default", AccountGlobal, &AccountCredentials{AccessKeyID: "AK"}))
	entries, err := os.ReadDir(filepath.Dir(p))
	require.NoError(t, err)
	require.Len(t, entries, 1, "only credentials.yml should remain")
	require.Equal(t, "credentials.yml", entries[0].Name())
}

// ⚠️ THE REGRESSION THAT MATTERS. SetAccountCredentials re-reads the whole file
// and writes it back, so before Extra/ExpiresAt existed it silently deleted every
// field these structs did not model, from EVERY profile, including ones the
// caller never named. A desktop sign-in erased the CLI's expiry warning for the
// whole file and nothing failed: the data just stopped being there.
func TestWritingOneProfilePreservesFieldsItDoesNotModel(t *testing.T) {
	p := credPath(t)
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o700))
	require.NoError(t, os.WriteFile(p, []byte(`profiles:
  other:
    current:
      accessKeyID: AKOTHER
      secretAccessKey: s
      expiresAt: 2026-08-09T00:00:00Z
      somethingAddedLater: keepme
`), 0o600))

	require.NoError(t, SetAccountCredentials(p, "default", AccountGlobal,
		&AccountCredentials{AccessKeyID: "NEW", SecretAccessKey: "x"}))

	raw, err := os.ReadFile(p)
	require.NoError(t, err)
	require.Contains(t, string(raw), "expiresAt", "a modelled field of an untouched profile was dropped")
	require.Contains(t, string(raw), "somethingAddedLater", "an UNMODELLED field of an untouched profile was dropped")
	require.Contains(t, string(raw), "keepme")
	require.Contains(t, string(raw), "NEW", "the write we asked for did not happen")
}

// A nil expiry means permanent and must not be invented on write.
func TestExpiryRoundTrips(t *testing.T) {
	p := credPath(t)
	at := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	require.NoError(t, SetAccountCredentials(p, "default", AccountCurrent,
		&AccountCredentials{AccessKeyID: "AK", SecretAccessKey: "s", ExpiresAt: &at}))

	f, err := LoadCredentialsFile(p)
	require.NoError(t, err)
	got := f.Account("default", AccountCurrent)
	require.NotNil(t, got.ExpiresAt)
	require.True(t, got.ExpiresAt.Equal(at))

	require.NoError(t, SetAccountCredentials(p, "default", AccountGlobal,
		&AccountCredentials{AccessKeyID: "G", SecretAccessKey: "s"}))
	f2, _ := LoadCredentialsFile(p)
	require.Nil(t, f2.Account("default", AccountGlobal).ExpiresAt, "a permanent credential must not gain an expiry")
	require.NotNil(t, f2.Account("default", AccountCurrent).ExpiresAt, "the other slot's expiry must survive")
}
