package configurator

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// File modes for the credentials file and the directory holding it.
//
// ⚠️ THESE ARE A FIX, NOT A CONVENTION. The CLI wrote this file 0644 and its
// directory 0755, so on every machine that has ever run `deployport login` the
// access keys were readable by any local user. Found 2026-08-07 on a real
// machine holding 84 key entries. Do not relax either constant.
const (
	credentialsFileMode = 0o600
	credentialsDirMode  = 0o700
)

// SaveCredentialsFile writes f to path, atomically and privately.
//
// ⚠️ ATOMIC BY RENAME, and the reason is not tidiness. This file is rewritten on
// every login and every account switch, and a plain truncate-then-write leaves a
// half-written credentials file behind if the process dies mid-write or a reader
// opens it at the wrong moment. A temp file in the same directory plus a rename
// means a reader sees either the old file or the new one and never a partial.
//
// The temp file is created with the final mode, so the secret is never briefly
// world-readable in between.
func SaveCredentialsFile(path string, f *CredentialsFile) error {
	if f == nil {
		return fmt.Errorf("credentials: refusing to write a nil file")
	}
	data, err := yaml.Marshal(f)
	if err != nil {
		return fmt.Errorf("credentials: serialize: %w", err)
	}
	return WriteCredentialsBytes(path, data)
}

// WriteCredentialsBytes writes already-serialized credentials to path,
// atomically and privately.
//
// ⚠️ THIS EXISTS SO THERE IS EXACTLY ONE IMPLEMENTATION OF THE DANGEROUS PART.
// The CLI keeps its own credential structs (it models fields corelib does not),
// so it cannot call SaveCredentialsFile. Before this, it had its own copy of the
// write and that copy used 0644 with a plain truncate, which is how every
// machine that ever ran `deployport login` ended up with world-readable access
// keys. Callers may own their own types; nobody owns their own write.
func WriteCredentialsBytes(path string, data []byte) error {
	full := os.ExpandEnv(path)
	dir := filepath.Dir(full)
	if err := os.MkdirAll(dir, credentialsDirMode); err != nil {
		return fmt.Errorf("credentials: create directory: %w", err)
	}
	// ⚠️ MkdirAll does nothing to a directory that already exists, and every
	// existing install has 0755. Tighten it explicitly.
	if err := os.Chmod(dir, credentialsDirMode); err != nil {
		return fmt.Errorf("credentials: tighten directory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".credentials-*.tmp")
	if err != nil {
		return fmt.Errorf("credentials: create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once the rename succeeds

	if err := tmp.Chmod(credentialsFileMode); err != nil {
		tmp.Close()
		return fmt.Errorf("credentials: set temp file mode: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("credentials: write: %w", err)
	}
	// ⚠️ Sync before rename. Without it the rename can be durable while the
	// contents are not, which on a crash yields an empty credentials file that
	// looks like a clean logout.
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("credentials: sync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("credentials: close: %w", err)
	}
	if err := os.Rename(tmpName, full); err != nil {
		return fmt.Errorf("credentials: replace: %w", err)
	}
	return nil
}

// RepairCredentialsPermissions tightens an EXISTING credentials file and its
// directory to the modes above, and reports whether anything changed.
//
// ⚠️ THIS EXISTS BECAUSE A WRITER ONLY FIXES FILES IT WRITES. Every machine that
// ran an older CLI is sitting at 0644 right now and will stay there until
// something rewrites the file, which for a user who is already logged in may be
// never. Call this on READ, not only on write.
//
// A missing file is not an error: there is nothing to repair.
func RepairCredentialsPermissions(path string) (repaired bool, err error) {
	full := os.ExpandEnv(path)

	if fi, statErr := os.Stat(full); statErr == nil {
		if fi.Mode().Perm() != credentialsFileMode {
			if err := os.Chmod(full, credentialsFileMode); err != nil {
				return repaired, fmt.Errorf("credentials: tighten file: %w", err)
			}
			repaired = true
		}
	} else if !os.IsNotExist(statErr) {
		return false, fmt.Errorf("credentials: stat: %w", statErr)
	}

	dir := filepath.Dir(full)
	if fi, statErr := os.Stat(dir); statErr == nil {
		if fi.Mode().Perm() != credentialsDirMode {
			if err := os.Chmod(dir, credentialsDirMode); err != nil {
				return repaired, fmt.Errorf("credentials: tighten directory: %w", err)
			}
			repaired = true
		}
	} else if !os.IsNotExist(statErr) {
		return repaired, fmt.Errorf("credentials: stat directory: %w", statErr)
	}

	return repaired, nil
}

// SetAccountCredentials writes one account slot of one profile, leaving every
// other profile and slot in the file untouched.
//
// ⚠️ IT RE-READS THE FILE BEFORE WRITING, deliberately. Two Deployport programs
// share this file (the CLI and the desktop app), so writing a CredentialsFile
// held in memory since startup would silently discard whatever the other one
// wrote in between. Read, modify the one slot, write.
//
// ⚠️ scope must be AccountGlobal or AccountCurrent. AccountAuto is a READ
// concept (it means "current, else global") and cannot identify a slot to write.
func SetAccountCredentials(path, profile string, scope AccountScope, creds *AccountCredentials) error {
	if profile == "" {
		return fmt.Errorf("credentials: profile is required")
	}
	if scope != AccountGlobal && scope != AccountCurrent {
		return fmt.Errorf("credentials: scope must be global or current, not auto")
	}

	f, err := LoadCredentialsFile(path)
	if err != nil {
		return err
	}
	if f.Profiles == nil {
		f.Profiles = map[string]*ProfileCredentials{}
	}
	p := f.Profiles[profile]
	if p == nil {
		p = &ProfileCredentials{}
		f.Profiles[profile] = p
	}
	switch scope {
	case AccountGlobal:
		p.Global = creds
	case AccountCurrent:
		p.Current = creds
	}
	return SaveCredentialsFile(path, f)
}
