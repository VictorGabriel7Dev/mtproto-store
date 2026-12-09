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
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"

	"filippo.io/age"
)

// Opt-in client-side encryption with age. OFF by default: with no key material
// configured the payload is stored verbatim, byte-identical to an unencrypted
// build. A passphrase (MTPROTO_STORE_AGE_PASSPHRASE, symmetric scrypt) is the
// simplest form and covers both encrypt and decrypt; asymmetric X25519 is also
// supported via MTPROTO_STORE_AGE_RECIPIENT (public key, to encrypt) and
// MTPROTO_STORE_AGE_IDENTITY (secret key or a path to one, to decrypt). Telegram
// channels are not end-to-end encrypted, so encryption keeps the payload private
// from the server; the caption metadata (name, sizes) is not encrypted.

func ageEncryptEnabled() bool {
	return os.Getenv("MTPROTO_STORE_AGE_PASSPHRASE") != "" || os.Getenv("MTPROTO_STORE_AGE_RECIPIENT") != ""
}

func ageDecryptAvailable() bool {
	return os.Getenv("MTPROTO_STORE_AGE_PASSPHRASE") != "" || os.Getenv("MTPROTO_STORE_AGE_IDENTITY") != ""
}

func ageRecipients() ([]age.Recipient, error) {
	if p := os.Getenv("MTPROTO_STORE_AGE_PASSPHRASE"); p != "" {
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
	if p := os.Getenv("MTPROTO_STORE_AGE_PASSPHRASE"); p != "" {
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

// encryptFileToTemp age-encrypts srcPath into a sibling temp file, returning the
// temp path and the plaintext sha256 and size (recorded in meta so a decrypting
// download can verify the original after decryption). The caller removes the temp.
func encryptFileToTemp(srcPath string) (encPath, plainSHA string, plainSize int64, err error) {
	recs, err := ageRecipients()
	if err != nil {
		return "", "", 0, err
	}
	in, err := os.Open(srcPath)
	if err != nil {
		return "", "", 0, err
	}
	defer in.Close()

	encPath = srcPath + ".mtps-enc"
	out, err := os.Create(encPath)
	if err != nil {
		return "", "", 0, err
	}
	w, err := age.Encrypt(out, recs...)
	if err != nil {
		out.Close()
		_ = os.Remove(encPath)
		return "", "", 0, err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), in)
	if err != nil {
		_ = w.Close()
		out.Close()
		_ = os.Remove(encPath)
		return "", "", 0, err
	}
	if err := w.Close(); err != nil { // flush the age footer
		out.Close()
		_ = os.Remove(encPath)
		return "", "", 0, err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(encPath)
		return "", "", 0, err
	}
	return encPath, hex.EncodeToString(h.Sum(nil)), n, nil
}

// decryptFile age-decrypts encPath onto outPath (atomic via a temp + rename).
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
	tmp := outPath + ".mtps-dec"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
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

// plainSHAOf extracts the plaintext sha256 from caption meta of an encrypted object.
func plainSHAOf(meta map[string]any) string {
	if meta != nil {
		if s, ok := meta["plain_sha256"].(string); ok {
			return s
		}
	}
	return ""
}

// isEncryptedMeta reports whether a stored object was encrypted at upload.
func isEncryptedMeta(meta map[string]any) bool {
	if meta == nil {
		return false
	}
	e, _ := meta["encrypted"].(bool)
	return e
}
