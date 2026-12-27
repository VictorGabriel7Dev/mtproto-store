package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

// TestStreamChunkingOffline exercises the exact chunking loop that uploadStream
// relies on (drainChunkToTemp + the boundary logic), without any network: it proves
// the chunks reassemble to the input, the per-part and whole-object sha256 match, and
// the part count is right at the hard edges (empty, exact multiple, remainder).
func TestStreamChunkingOffline(t *testing.T) {
	t.Setenv("MTPROTO_STORE_STATE", t.TempDir())
	const chunk = int64(1000)
	rng := rand.New(rand.NewSource(11))

	cases := []struct {
		size      int
		wantParts int
	}{
		{0, 1},    // empty stream -> one empty part
		{1, 1},    // single short chunk
		{999, 1},  // just under a chunk
		{1000, 1}, // exactly one chunk (no trailing empty part)
		{1001, 2}, // one chunk + 1 byte
		{2000, 2}, // exact multiple of two chunks (no trailing empty part)
		{2500, 3}, // two chunks + remainder
	}

	for _, tc := range cases {
		src := make([]byte, tc.size)
		_, _ = rng.Read(src)
		r := bytes.NewReader(src)
		whole := sha256.New()
		var reassembled []byte
		var total int64
		idx := 0
		for {
			tmpPath, n, partSHA, eof, err := drainChunkToTemp(r, chunk, whole)
			if err != nil {
				t.Fatalf("size %d: drain chunk %d: %v", tc.size, idx, err)
			}
			if n == 0 && idx > 0 {
				_ = os.Remove(tmpPath)
				break
			}
			data, err := os.ReadFile(tmpPath)
			if err != nil {
				t.Fatalf("size %d: read temp: %v", tc.size, err)
			}
			if int64(len(data)) != n {
				t.Fatalf("size %d part %d: temp has %d bytes, n=%d", tc.size, idx, len(data), n)
			}
			if got := hex.EncodeToString(sha256sum(data)); got != partSHA {
				t.Fatalf("size %d part %d: part sha %s != %s", tc.size, idx, got, partSHA)
			}
			reassembled = append(reassembled, data...)
			_ = os.Remove(tmpPath)
			total += n
			idx++
			if eof {
				break
			}
		}
		if !bytes.Equal(reassembled, src) {
			t.Fatalf("size %d: reassembled bytes differ", tc.size)
		}
		if total != int64(tc.size) {
			t.Fatalf("size %d: total=%d", tc.size, total)
		}
		if idx != tc.wantParts {
			t.Fatalf("size %d: parts=%d want %d", tc.size, idx, tc.wantParts)
		}
		if got := hex.EncodeToString(whole.Sum(nil)); got != hex.EncodeToString(sha256sum(src)) {
			t.Fatalf("size %d: whole sha mismatch", tc.size)
		}
	}
}

func sha256sum(b []byte) []byte {
	h := sha256.Sum256(b)
	return h[:]
}

// TestUploadStreamRefusesEmpty: an empty stream is refused before any request is made.
func TestUploadStreamRefusesEmpty(t *testing.T) {
	t.Setenv("MTPROTO_STORE_STATE", t.TempDir())
	_, _, _, err := uploadStream(t.Context(), nil, nil, nil, bytes.NewReader(nil), "x", "", "", false, nil)
	if !errors.Is(err, errEmptyObject) {
		t.Fatalf("got %v", err)
	}
	left, _ := filepath.Glob(filepath.Join(getStateDir(), "staging", "*"))
	if len(left) != 0 {
		t.Fatalf("temp left behind: %v", left)
	}
}
