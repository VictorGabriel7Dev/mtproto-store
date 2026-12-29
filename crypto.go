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
	"context"
	"errors"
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
// process environment (/proc/<pid>/environ). A file that is named but unreadable or
// empty is an error: the caller must never fall back to storing plaintext.
func agePassphrase() (string, error) {
	if p := os.Getenv("MTPROTO_STORE_AGE_PASSPHRASE"); p != "" {
		return p, nil
	}
	f := strings.TrimSpace(os.Getenv("MTPROTO_STORE_AGE_PASSPHRASE_FILE"))
	if f == "" {
		return "", nil
	}
	b, err := os.ReadFile(f)
	if err != nil {
		return "", fmt.Errorf("MTPROTO_STORE_AGE_PASSPHRASE_FILE: %w", err)
	}
	p := strings.TrimRight(string(b), "\r\n")
	if p == "" {
		return "", fmt.Errorf("MTPROTO_STORE_AGE_PASSPHRASE_FILE: %s is empty", f)
	}
	return p, nil
}

// passphraseConfigured reports whether a passphrase source is named at all, readable or
// not, so a broken source fails the operation instead of silently disabling encryption.
func passphraseConfigured() bool {
	return os.Getenv("MTPROTO_STORE_AGE_PASSPHRASE") != "" ||
		strings.TrimSpace(os.Getenv("MTPROTO_STORE_AGE_PASSPHRASE_FILE")) != ""
}

// encryptionRequired reports MTPROTO_STORE_REQUIRE_ENCRYPTION. With it, nothing is stored
// or accepted in the clear, whatever happened to the key variables or whoever posted the
// object. Any value other than an explicit "no" turns it on.
func encryptionRequired() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("MTPROTO_STORE_REQUIRE_ENCRYPTION"))) {
	case "", "0", "no", "off", "false":
		return false
	}
	return true
}

// checkCanEncrypt refuses an upload that would be stored in the clear against
// MTPROTO_STORE_REQUIRE_ENCRYPTION.
func checkCanEncrypt() error {
	if encryptionRequired() && !ageEncryptEnabled() {
		return errors.New("MTPROTO_STORE_REQUIRE_ENCRYPTION is set but no passphrase or recipient is")
	}
	return nil
}

// checkCanDecrypt runs before a transfer: without a usable key, or for an object that is
// not encrypted when it has to be, the failure would otherwise only show after it.
func checkCanDecrypt(encrypted bool) error {
	if !encrypted {
		if encryptionRequired() {
			return errors.New("object is not encrypted and MTPROTO_STORE_REQUIRE_ENCRYPTION is set")
		}
		return nil
	}
	if !ageDecryptAvailable() {
		return errNoKey
	}
	_, err := ageIdentities()
	return err
}

func ageEncryptEnabled() bool {
	return passphraseConfigured() || os.Getenv("MTPROTO_STORE_AGE_RECIPIENT") != ""
}

func ageDecryptAvailable() bool {
	return passphraseConfigured() || os.Getenv("MTPROTO_STORE_AGE_IDENTITY") != ""
}

func ageRecipients() ([]age.Recipient, error) {
	p, err := agePassphrase()
	if err != nil {
		return nil, err
	}
	if p != "" {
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

// maxScryptWork is the most expensive passphrase object accepted, as a power of two. This
// tool writes 18 (256 MiB of memory). The library would accept 22 (4 GiB), enough for a
// forged object to exhaust the memory of a phone.
const maxScryptWork = 19

func ageIdentities() ([]age.Identity, error) {
	p, err := agePassphrase()
	if err != nil {
		return nil, err
	}
	if p != "" {
		id, err := age.NewScryptIdentity(p)
		if err != nil {
			return nil, err
		}
		id.SetMaxWorkFactor(maxScryptWork)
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
func encryptFileToTemp(ctx context.Context, srcPath string) (encPath string, plainSize int64, err error) {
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
	n, err := io.Copy(w, ctxReader{ctx, in})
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
func decryptFile(ctx context.Context, encPath, outPath string) error {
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
		return fail("ERR_DOWNLOAD", err)
	}
	tmp := out.Name()
	dst := &outputWriter{w: out}
	_, err = io.Copy(dst, ctxReader{ctx, r})
	if cErr := out.Close(); cErr != nil && err == nil {
		dst.err = cErr
	}
	if err == nil && dst.err == nil {
		dst.err = os.Rename(tmp, outPath)
	}
	if err != nil || dst.err != nil {
		_ = os.Remove(tmp) // it holds plaintext
	}
	if dst.err != nil {
		return fail("ERR_DOWNLOAD", fmt.Errorf("write output: %w", dst.err))
	}
	return err
}

// encryptStream returns a reader yielding src age-encrypted. An error on the source or
// encryption side surfaces from Read tagged ERR_ENCRYPT, so the caller can tell it from
// a transfer failure. Closing the reader early releases the worker.
func encryptStream(src io.Reader, recs []age.Recipient) *io.PipeReader {
	pr, pw := io.Pipe()
	go func() {
		w, err := age.Encrypt(pw, recs...)
		if err == nil {
			if _, err = io.Copy(w, src); err == nil {
				err = w.Close() // flush the age footer
			}
		}
		if err != nil {
			err = fail("ERR_ENCRYPT", err)
		}
		_ = pw.CloseWithError(err) // nil => plain EOF
	}()
	return pr
}

var errNoKey = errors.New("object is encrypted: set MTPROTO_STORE_AGE_PASSPHRASE, MTPROTO_STORE_AGE_PASSPHRASE_FILE or MTPROTO_STORE_AGE_IDENTITY")

// errConsumerStopped is what the producer of decryptStream sees once decryption or the
// output has already failed: a consequence, never the cause to report.
var errConsumerStopped = errors.New("consumer stopped")

// decryptStream runs produce, which writes the stored ciphertext, and writes the
// plaintext to out. A genuine producer failure (transfer, sha256) wins over the decrypt
// error it causes downstream. A failing out (a full disk, a closed pipe) is ERR_DOWNLOAD,
// as it is for an object that is not encrypted, and only a failed decryption is ERR_DECRYPT.
func decryptStream(produce func(w io.Writer) error, out io.Writer, ids []age.Identity) error {
	pr, pw := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := produce(pw)
		_ = pw.CloseWithError(err)
		done <- err
	}()
	r, err := age.Decrypt(pr, ids...)
	dst := &outputWriter{w: out}
	if err == nil {
		_, err = io.Copy(dst, r)
	}
	if err != nil {
		_ = pr.CloseWithError(errConsumerStopped) // unblock a producer stuck in Write
	}
	if pErr := <-done; pErr != nil && !errors.Is(pErr, errConsumerStopped) {
		return pErr
	}
	if dst.err != nil {
		return fail("ERR_DOWNLOAD", fmt.Errorf("write output: %w", dst.err))
	}
	if err != nil {
		return fail("ERR_DECRYPT", err)
	}
	return nil
}

// outputWriter remembers a failure of w, to tell it from a failure to decrypt.
type outputWriter struct {
	w   io.Writer
	err error
}

func (o *outputWriter) Write(p []byte) (int, error) {
	n, err := o.w.Write(p)
	if err != nil {
		o.err = err
	}
	return n, err
}

// isEncryptedMeta reports whether a stored object was encrypted at upload.
func isEncryptedMeta(meta map[string]any) bool {
	if meta == nil {
		return false
	}
	e, _ := meta["encrypted"].(bool)
	return e
}
