// ======================================================================
//  MTPROTO-STORE  ::  Telegram as unlimited object storage over MTProto
//  A single self-contained CLI: log in, upload, download, list.
//
//  Copyright (C) 2026  Ash (@ash-iir) & VictorGabriel7Dev
//  SPDX-License-Identifier: AGPL-3.0-or-later
//  Originally authored by @ash-iir; full credit for the original work goes to its author.
//
//  Free software under the GNU AGPL v3 or later. NETWORK COPYLEFT: run a
//  modified version, even as a service, and you MUST offer its source.
//
//  Site      : https://victorgabriel.dev
//  Source    : https://github.com/VictorGabriel7Dev/mtproto-store
//  GitHub    : @VictorGabriel7Dev https://github.com/VictorGabriel7Dev
//  Telegram  : @VictorGabriel_Dev https://t.me/VictorGabriel_Dev
//  Discord   : @VictorGabriel.dev https://discord.com/users/1481407654458036265
//  LinkedIn  : in/victorgabriel-dev https://www.linkedin.com/in/victorgabriel-dev
//  Instagram : @VictorGabriel_Dev https://www.instagram.com/VictorGabriel_Dev
//  WhatsApp  : @VictorGabriel_Dev https://wa.me/@VictorGabriel_Dev
//  E-mail    : contato@victorgabriel.dev
// ======================================================================

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"filippo.io/age"
)

// Opt-in client-side encryption with age. OFF by default: with no key material
// configured the payload is stored verbatim, byte-identical to an unencrypted
// build. A passphrase (MTPROTO_STORE_AGE_PASSPHRASE, symmetric scrypt) is the
// simplest form and covers both encrypt and decrypt; MTPROTO_STORE_AGE_PASSPHRASE_FILE
// reads it from a file instead, keeping it out of the process environment. Asymmetric
// X25519 is also supported via MTPROTO_STORE_AGE_RECIPIENT (public key, to encrypt)
// and MTPROTO_STORE_AGE_IDENTITY (secret key or a path to one, to decrypt). Telegram
// channels are not end-to-end encrypted, so encryption keeps the payload private from
// the server. age is an authenticated format (AEAD): any tampering or corruption of
// the stored ciphertext makes decryption fail closed, so no separate plaintext digest
// is stored. The caption metadata (original name and sizes) is NOT encrypted.

// agePassphrase returns the symmetric passphrase from MTPROTO_STORE_AGE_PASSPHRASE,
// or from the file named by MTPROTO_STORE_AGE_PASSPHRASE_FILE (trailing newline
// trimmed), "" if neither is set. The file form avoids exposing the secret via the
// process environment (/proc/<pid>/environ).
func agePassphrase() string {
	if p := os.Getenv("MTPROTO_STORE_AGE_PASSPHRASE"); p != "" {
		return p
	}
	if f := strings.TrimSpace(os.Getenv("MTPROTO_STORE_AGE_PASSPHRASE_FILE")); f != "" {
		if b, err := os.ReadFile(f); err == nil {
			return strings.TrimRight(string(b), "\r\n")
		}
	}
	return ""
}

func ageEncryptEnabled() bool {
	return agePassphrase() != "" || os.Getenv("MTPROTO_STORE_AGE_RECIPIENT") != ""
}

func ageDecryptAvailable() bool {
	return agePassphrase() != "" || os.Getenv("MTPROTO_STORE_AGE_IDENTITY") != ""
}

func ageRecipients() ([]age.Recipient, error) {
	if p := agePassphrase(); p != "" {
		r, err := age.NewScryptRecipient(p)
		if err != nil {
			return nil, err
		}
		return []age.Recipient{r}, nil
	}
	var rs []age.Recipient
	for _, s := range strings.Fields(os.Getenv("MTPROTO_STORE_AGE_RECIPIENT")) {
		r, err := age.ParseX25519Recipient(s)
		if err != nil {
			return nil, err
		}
		rs = append(rs, r)
	}
	if len(rs) == 0 {
		return nil, fmt.Errorf("no age recipient configured")
	}
	return rs, nil
}

func ageIdentities() ([]age.Identity, error) {
	if p := agePassphrase(); p != "" {
		id, err := age.NewScryptIdentity(p)
		if err != nil {
			return nil, err
		}
		return []age.Identity{id}, nil
	}
	v := strings.TrimSpace(os.Getenv("MTPROTO_STORE_AGE_IDENTITY"))
	if v == "" {
		return nil, fmt.Errorf("no age identity configured")
	}
	// v is an identity string ("AGE-SECRET-KEY-1...") or a path to a file holding one.
	data := v
	if fi, err := os.Stat(v); err == nil && !fi.IsDir() {
		b, rErr := os.ReadFile(v)
		if rErr != nil {
			return nil, rErr
		}
		data = string(b)
	}
	var ids []age.Identity
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		id, err := age.ParseX25519Identity(line)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("no age identity parsed")
	}
	return ids, nil
}

// encryptFileToTemp age-encrypts srcPath into a unique 0600 temp file under the
// state staging directory (not next to the source, so a leftover from a crash is
// never picked up by a later upload --dir), returning the temp path and the
// plaintext size (recorded in meta so a decrypting download reports the logical
// size). The caller removes the temp.
func encryptFileToTemp(srcPath string) (encPath string, plainSize int64, err error) {
	recs, err := ageRecipients()
	if err != nil {
		return "", 0, err
	}
	in, err := os.Open(srcPath)
	if err != nil {
		return "", 0, err
	}
	defer in.Close()

	stageDir := filepath.Join(getStateDir(), "staging")
	if err := os.MkdirAll(stageDir, 0700); err != nil {
		return "", 0, err
	}
	out, err := os.CreateTemp(stageDir, "enc-*.mtps")
	if err != nil {
		return "", 0, err
	}
	encPath = out.Name()
	w, err := age.Encrypt(out, recs...)
	if err != nil {
		out.Close()
		_ = os.Remove(encPath)
		return "", 0, err
	}
	n, err := io.Copy(w, in)
	if err != nil {
		_ = w.Close()
		out.Close()
		_ = os.Remove(encPath)
		return "", 0, err
	}
	if err := w.Close(); err != nil { // flush the age footer
		out.Close()
		_ = os.Remove(encPath)
		return "", 0, err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(encPath)
		return "", 0, err
	}
	return encPath, n, nil
}

// decryptFile age-decrypts encPath onto outPath (atomic via a unique 0600 temp in
// the destination directory + rename). age authenticates the ciphertext, so a wrong
// key or any tampering fails here rather than producing a bad plaintext.
func decryptFile(encPath, outPath string) error {
	ids, err := ageIdentities()
	if err != nil {
		return err
	}
	in, err := os.Open(encPath)
	if err != nil {
		return err
	}
	defer in.Close()
	r, err := age.Decrypt(in, ids...)
	if err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(outPath), "dec-*.mtps")
	if err != nil {
		return err
	}
	tmp := out.Name()
	if _, err := io.Copy(out, r); err != nil {
		out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, outPath)
}

// isEncryptedMeta reports whether a stored object was encrypted at upload.
func isEncryptedMeta(meta map[string]any) bool {
	if meta == nil {
		return false
	}
	e, _ := meta["encrypted"].(bool)
	return e
}
