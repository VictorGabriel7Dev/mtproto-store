package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

// TestChunkBoundaries checks the tiling is contiguous, non-overlapping, bounded by
// the chunk size, and covers exactly the whole file for a range of sizes.
func TestChunkBoundaries(t *testing.T) {
	cases := []struct{ size, chunk int64 }{
		{0, 100}, {1, 100}, {99, 100}, {100, 100}, {101, 100},
		{250, 100}, {1 << 20, 1 << 18}, {7_000_003, 1_000_000},
	}
	for _, c := range cases {
		bs := chunkBoundaries(c.size, c.chunk)
		if len(bs) == 0 {
			t.Fatalf("size=%d chunk=%d: no parts", c.size, c.chunk)
		}
		var prev, covered int64
		for i, b := range bs {
			off, n := b[0], b[1]
			if off != prev {
				t.Fatalf("size=%d chunk=%d: part %d starts at %d, want %d (gap/overlap)", c.size, c.chunk, i, off, prev)
			}
			if c.size > 0 && (n <= 0 || n > c.chunk) {
				t.Fatalf("size=%d chunk=%d: part %d length %d out of (0, chunk]", c.size, c.chunk, i, n)
			}
			covered += n
			prev = off + n
		}
		if covered != c.size {
			t.Fatalf("size=%d chunk=%d: covered %d, want %d", c.size, c.chunk, covered, c.size)
		}
	}
}

// TestSplitReassembleRoundTrip proves that splitting a file by chunkBoundaries into
// independent part files (exactly as the uploader reads each part via SectionReader)
// and then concatenating those parts in order reproduces the original bytes and
// sha256 - the data-integrity guarantee of the split/reassembly subsystem, checked
// without any network.
func TestSplitReassembleRoundTrip(t *testing.T) {
	dir := t.TempDir()
	// A few full chunks plus a non-aligned tail, and a hole-free random payload.
	size := int64(5*1000 + 321)
	chunk := int64(1000)
	src := make([]byte, size)
	rng := rand.New(rand.NewSource(1))
	_, _ = rng.Read(src)
	wantSum := sha256.Sum256(src)

	srcPath := filepath.Join(dir, "src.bin")
	if err := os.WriteFile(srcPath, src, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	// Split: write each boundary to its own part file, hashing per part.
	bs := chunkBoundaries(size, chunk)
	partPaths := make([]string, len(bs))
	partSums := make([]string, len(bs))
	for i, b := range bs {
		sr := io.NewSectionReader(f, b[0], b[1])
		pp := filepath.Join(dir, "part.bin."+hex.EncodeToString([]byte{byte(i)}))
		pf, err := os.Create(pp)
		if err != nil {
			t.Fatal(err)
		}
		h := sha256.New()
		if _, err := io.Copy(io.MultiWriter(pf, h), sr); err != nil {
			t.Fatal(err)
		}
		pf.Close()
		partPaths[i] = pp
		partSums[i] = hex.EncodeToString(h.Sum(nil))
	}

	// Reassemble: concatenate parts in order, hashing the whole and verifying each
	// part sha on the way (mirrors download reassembly).
	out := filepath.Join(dir, "out.bin")
	of, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	whole := sha256.New()
	for i, pp := range partPaths {
		pf, err := os.Open(pp)
		if err != nil {
			t.Fatal(err)
		}
		ph := sha256.New()
		if _, err := io.Copy(io.MultiWriter(of, whole, ph), pf); err != nil {
			t.Fatal(err)
		}
		pf.Close()
		if got := hex.EncodeToString(ph.Sum(nil)); got != partSums[i] {
			t.Fatalf("part %d sha mismatch on reassembly: got %s want %s", i, got, partSums[i])
		}
	}
	of.Close()

	if got := hex.EncodeToString(whole.Sum(nil)); got != hex.EncodeToString(wantSum[:]) {
		t.Fatalf("whole-file sha mismatch: got %s want %s", got, hex.EncodeToString(wantSum[:]))
	}
	back, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back, src) {
		t.Fatalf("reassembled bytes differ from source (len got=%d want=%d)", len(back), len(src))
	}
}
