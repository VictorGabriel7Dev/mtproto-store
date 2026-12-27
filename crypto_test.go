package main

import (
	"bytes"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

// TestAgeEncryptDecryptRoundTrip proves the opt-in encryption is reversible and
// that a wrong key fails closed - checked offline, without any network.
func TestAgeEncryptDecryptRoundTrip(t *testing.T) {
	t.Setenv("MTPROTO_STORE_AGE_PASSPHRASE", "correct horse battery staple")

	dir := t.TempDir()
	// Keep the encryption temp (written under the state staging dir) inside the test
	// sandbox instead of the real $HOME/.mtproto-store.
	t.Setenv("MTPROTO_STORE_STATE", dir)
	src := make([]byte, 200003)
	rng := rand.New(rand.NewSource(7))
	_, _ = rng.Read(src)
	srcPath := filepath.Join(dir, "p.bin")
	if err := os.WriteFile(srcPath, src, 0600); err != nil {
		t.Fatal(err)
	}

	encPath, plainSize, err := encryptFileToTemp(t.Context(), srcPath)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if plainSize != int64(len(src)) {
		t.Fatalf("plainSize=%d want %d", plainSize, len(src))
	}
	ct, err := os.ReadFile(encPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(ct, src) {
		t.Fatal("ciphertext equals plaintext")
	}

	outPath := filepath.Join(dir, "out.bin")
	if err := decryptFile(t.Context(), encPath, outPath); err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	back, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back, src) {
		t.Fatal("decrypted bytes differ from source")
	}

	// A wrong passphrase must fail to decrypt (fail closed).
	t.Setenv("MTPROTO_STORE_AGE_PASSPHRASE", "wrong passphrase")
	if err := decryptFile(t.Context(), encPath, filepath.Join(dir, "x.bin")); err == nil {
		t.Fatal("decrypt with wrong passphrase should have failed")
	}
}

// TestPassphraseFileFailsClosed: a passphrase file that is named but missing or empty
// must fail the operation, never switch encryption off.
func TestPassphraseFileFailsClosed(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty")
	if err := os.WriteFile(empty, []byte("\n"), 0600); err != nil {
		t.Fatal(err)
	}
	good := filepath.Join(dir, "good")
	if err := os.WriteFile(good, []byte("correct horse\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MTPROTO_STORE_AGE_PASSPHRASE", "")
	t.Setenv("MTPROTO_STORE_AGE_RECIPIENT", "")
	t.Setenv("MTPROTO_STORE_AGE_IDENTITY", "")
	for _, bad := range []string{filepath.Join(dir, "missing"), empty} {
		t.Setenv("MTPROTO_STORE_AGE_PASSPHRASE_FILE", bad)
		if !ageEncryptEnabled() || !ageDecryptAvailable() {
			t.Fatalf("%s: encryption silently off", bad)
		}
		if _, err := ageRecipients(); err == nil {
			t.Fatalf("%s: recipients should fail", bad)
		}
		if _, err := ageIdentities(); err == nil {
			t.Fatalf("%s: identities should fail", bad)
		}
	}
	t.Setenv("MTPROTO_STORE_AGE_PASSPHRASE_FILE", good)
	if p, err := agePassphrase(); err != nil || p != "correct horse" {
		t.Fatalf("got %q, %v", p, err)
	}
	t.Setenv("MTPROTO_STORE_AGE_PASSPHRASE_FILE", "")
	if ageEncryptEnabled() || ageDecryptAvailable() {
		t.Fatal("encryption on with nothing configured")
	}
}
