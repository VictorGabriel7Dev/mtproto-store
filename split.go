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
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
)

// A file larger than one document can hold (see maxDocParts) is stored as N part
// documents tied together by a manifest document. The manifest's own message id
// is the handle the caller receives; download fetches the manifest, then every
// part, verifies each part's sha256 and the whole-file sha256, and reassembles
// them in order. This is what makes "unlimited object storage" true per object,
// not only in aggregate.

// manifestMarker identifies a manifest document's caption so download/list/delete
// can tell a manifest from a plain single-file object or a bare part.
const manifestMarker = "mtproto-store/manifest@1"

// errSHAMismatch tags an integrity failure during reassembly so the caller maps it
// to ERR_VERIFY rather than a generic download error.
var errSHAMismatch = errors.New("sha256 mismatch")

// maxDocParts is the most transfer parts Telegram takes for one document. At the largest
// part size (512 KiB) that is just under 2 GiB.
const maxDocParts = 3999

// cfgChunkSize is the maximum bytes per part document. The default is 1900 MiB, or less
// when a smaller MTPROTO_STORE_PART_KB would need more than maxDocParts for that.
func cfgChunkSize() int64 {
	if mb := envInt("MTPROTO_STORE_CHUNK_MB", 0); mb > 0 {
		return int64(mb) * 1024 * 1024
	}
	return min(1900*1024*1024, maxDocParts*int64(cfgPartSize()))
}

// needsSplit reports whether a file of this size must be split into parts.
func needsSplit(size int64) bool {
	return size > cfgChunkSize()
}

type manifestPart struct {
	Index     int    `json:"index"`
	MessageID int    `json:"message_id"`
	SHA256    string `json:"sha256"`
	Size      int64  `json:"size"`
}

type fileManifest struct {
	Marker    string         `json:"marker"`
	Name      string         `json:"name"`
	Size      int64          `json:"size"`
	SHA256    string         `json:"sha256"`
	PartCount int            `json:"part_count"`
	Parts     []manifestPart `json:"parts"`
}

// chunkBoundaries returns the [offset, length] ranges that tile a file of the
// given size at chunk granularity: contiguous, non-overlapping, covering exactly
// [0, size). A zero-size file yields a single empty part so it still round-trips.
// This is the single source of truth shared by the splitter and the offline test.
func chunkBoundaries(size, chunk int64) [][2]int64 {
	if chunk <= 0 {
		chunk = cfgChunkSize()
	}
	if size <= 0 {
		return [][2]int64{{0, 0}}
	}
	var out [][2]int64
	for off := int64(0); off < size; off += chunk {
		n := chunk
		if off+n > size {
			n = size - off
		}
		out = append(out, [2]int64{off, n})
	}
	return out
}

// isManifestMeta / isPartMeta classify a document by its caption metadata, so
// list-remote shows logical objects (single files and manifests) and hides the
// bare part documents a manifest ties together.
func isManifestMeta(meta map[string]any) bool {
	if meta == nil {
		return false
	}
	m, _ := meta["marker"].(string)
	return m == manifestMarker
}

func isPartMeta(meta map[string]any) bool {
	if meta == nil {
		return false
	}
	p, _ := meta["part"].(bool)
	return p
}

// sendDoc posts an already-uploaded file into the channel with a JSON caption and
// returns its message id. Shared by single-file, part and manifest uploads.
func sendDoc(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, inFile tg.InputFileClass, fileName string, caption map[string]any) (int, error) {
	capBytes, _ := json.Marshal(caption)
	res, err := api.MessagesSendMedia(ctx, &tg.MessagesSendMediaRequest{
		Peer: peer,
		Media: &tg.InputMediaUploadedDocument{
			File:     inFile,
			MimeType: "application/octet-stream",
			Attributes: []tg.DocumentAttributeClass{
				&tg.DocumentAttributeFilename{FileName: fileName},
			},
		},
		Message:  string(capBytes),
		RandomID: rand.Int63(),
	})
	if err != nil {
		return 0, err
	}
	id := extractMsgID(res)
	if id == 0 {
		return 0, fmt.Errorf("could not resolve stored message id for %s", fileName)
	}
	return id, nil
}

// maxMessageBatch is the most message ids Telegram takes in one request.
const maxMessageBatch = 100

// onlyParts returns the ids that hold a part of a split object. A manifest is just a
// document, so one written by someone else could name any message in the channel.
func onlyParts(ctx context.Context, api *tg.Client, ch *tg.InputPeerChannel, ids []int) ([]int, error) {
	var parts []int
	for batch := range slices.Chunk(ids, maxMessageBatch) {
		req := &tg.ChannelsGetMessagesRequest{Channel: &tg.InputChannel{ChannelID: ch.ChannelID, AccessHash: ch.AccessHash}}
		for _, id := range batch {
			req.ID = append(req.ID, &tg.InputMessageID{ID: id})
		}
		res, err := api.ChannelsGetMessages(ctx, req)
		if err != nil {
			return nil, err
		}
		mod, ok := res.AsModified()
		if !ok {
			continue
		}
		for _, mClass := range mod.GetMessages() {
			if msg, _, meta, ok := storedDoc(mClass); ok && isPartMeta(meta) {
				parts = append(parts, msg.ID)
			}
		}
	}
	return parts, nil
}

// deleteMessages deletes ids from the channel in batches and returns the total
// affected count. It stops at the first failing batch.
func deleteMessages(ctx context.Context, api *tg.Client, ch *tg.InputPeerChannel, ids []int) (int, error) {
	total := 0
	for batch := range slices.Chunk(ids, maxMessageBatch) {
		res, err := api.ChannelsDeleteMessages(ctx, &tg.ChannelsDeleteMessagesRequest{
			Channel: &tg.InputChannel{ChannelID: ch.ChannelID, AccessHash: ch.AccessHash},
			ID:      batch,
		})
		if err != nil {
			return total, err
		}
		total += res.PtsCount
	}
	return total, nil
}

// rollbackParts best-effort deletes the parts of an aborted split. The usual cause is
// the operation deadline, so it runs on a detached context; the connection itself
// outlives that deadline by rollbackGrace (see runClient), otherwise the delete
// would have no transport left to travel on.
func rollbackParts(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, posted []int) {
	ch, ok := peer.(*tg.InputPeerChannel)
	if !ok || len(posted) == 0 {
		return
	}
	cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), rollbackTimeout)
	defer cancel()
	_, _ = deleteMessages(cctx, api, ch, posted)
}

// uploadLargeFile stores a file above the size ceiling as part documents plus a
// manifest document, and returns the manifest message id (the caller's handle)
// and the number of parts.
func uploadLargeFile(ctx context.Context, api *tg.Client, u *uploader.Uploader, peer tg.InputPeerClass, filePath, fileName, wholeSHA string, size int64, label, opid string, extra map[string]any) (manifestID int, partCount int, err error) {
	f, err := os.Open(filePath)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()

	// An aborted split leaves orphan part-documents with no manifest; they are
	// hidden from list-remote (isPartMeta) and would leak storage invisibly. On any
	// failure before the manifest lands, best-effort delete the parts already posted.
	var posted []int
	defer func() {
		if err != nil && !errors.Is(err, errManifestUnknown) {
			rollbackParts(ctx, api, peer, posted)
		}
	}()

	bounds := chunkBoundaries(size, cfgChunkSize())
	parts := make([]manifestPart, 0, len(bounds))
	whole := sha256.New()
	for i, b := range bounds {
		ph := sha256.New()
		sr := io.NewSectionReader(f, b[0], b[1])
		partName := fmt.Sprintf("%s.part%04d", fileName, i)
		inFile, upErr := u.Upload(ctx, uploader.NewUpload(partName, io.TeeReader(sr, io.MultiWriter(ph, whole)), b[1]))
		if upErr != nil {
			return 0, 0, fmt.Errorf("upload part %d/%d of %s: %w", i+1, len(bounds), fileName, upErr)
		}
		partSHA := hex.EncodeToString(ph.Sum(nil))
		capm := map[string]any{
			"part":   true,
			"index":  i,
			"of":     len(bounds),
			"name":   fileName,
			"sha256": partSHA,
			"size":   b[1],
		}
		id, sendErr := sendDoc(ctx, api, peer, inFile, partName, capm)
		if sendErr != nil {
			return 0, 0, fmt.Errorf("send part %d/%d of %s: %w", i+1, len(bounds), fileName, sendErr)
		}
		posted = append(posted, id)
		parts = append(parts, manifestPart{Index: i, MessageID: id, SHA256: partSHA, Size: b[1]})
		if opid != "" {
			pct := int(float64(i+1) / float64(len(bounds)+1) * 95)
			updateProgress(opid, fmt.Sprintf("telegram: %s part %d/%d", fileName, i+1, len(bounds)), fileName, pct)
		}
	}

	if hex.EncodeToString(whole.Sum(nil)) != wholeSHA {
		return 0, 0, fmt.Errorf("%s: %w", fileName, errFileChanged)
	}

	m := fileManifest{Name: fileName, Size: size, SHA256: wholeSHA, Parts: parts}
	manifestID, err = storeManifest(ctx, api, u, peer, m, label, extra)
	if err != nil {
		return 0, 0, err
	}
	return manifestID, len(parts), nil
}

// storeManifest posts the manifest that ties the parts together and returns its message
// id. An error that wraps errManifestUnknown means the parts must not be deleted.
func storeManifest(ctx context.Context, api *tg.Client, u *uploader.Uploader, peer tg.InputPeerClass, m fileManifest, label string, extra map[string]any) (int, error) {
	m.Marker, m.PartCount = manifestMarker, len(m.Parts)
	mb, err := json.Marshal(m)
	if err != nil {
		return 0, err
	}
	fileName := m.Name + ".manifest.json"
	inFile, err := u.FromBytes(ctx, fileName, mb)
	if err != nil {
		return 0, fmt.Errorf("upload manifest of %s: %w", m.Name, err)
	}
	capm := map[string]any{
		"marker":     manifestMarker,
		"name":       m.Name,
		"size":       m.Size,
		"sha256":     m.SHA256,
		"part_count": m.PartCount,
	}
	if label != "" {
		capm["label"] = label
	}
	for k, v := range extra {
		capm[k] = v
	}
	id, err := sendDoc(ctx, api, peer, inFile, fileName, capm)
	if err != nil {
		err = fmt.Errorf("send manifest of %s: %w", m.Name, err)
		if rErr := removeLostManifest(ctx, api, peer, m.Parts); rErr != nil {
			err = fmt.Errorf("%w (%w: %w)", err, errManifestUnknown, rErr)
		}
		return 0, err
	}
	return id, nil
}

// errManifestUnknown marks a failed upload whose manifest may be in the channel. Its parts
// are kept: without them, a complete looking object could not be downloaded.
var errManifestUnknown = errors.New("its parts were kept, since the manifest may have been stored")

// errFileChanged refuses to store a file that was modified between hashing and sending: its
// recorded sha256 would not match, and it could never be downloaded.
var errFileChanged = errors.New("file changed while it was being uploaded")

// removeLostManifest deletes the manifest of parts, if it is there. Sending it can fail on
// this side after the server stored it (a deadline, a stop request, a lost answer).
func removeLostManifest(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, parts []manifestPart) error {
	ch, ok := peer.(*tg.InputPeerChannel)
	if !ok || len(parts) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), lostManifestTimeout)
	defer cancel()
	last := parts[len(parts)-1].MessageID
	history, err := api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{Peer: peer, MinID: last, Limit: 100})
	if err != nil {
		return err
	}
	mod, ok := history.AsModified()
	if !ok {
		return nil
	}
	var found []int
	for _, mClass := range mod.GetMessages() {
		msg, doc, meta, ok := storedDoc(mClass)
		if !ok || msg.ID <= last || !isManifestMeta(meta) {
			continue
		}
		m, err := manifestFromDoc(ctx, api, doc)
		if errors.Is(err, errManifestParse) {
			continue
		}
		if err != nil {
			return err
		}
		if len(m.Parts) > 0 && m.Parts[0].MessageID == parts[0].MessageID {
			found = append(found, msg.ID)
		}
	}
	_, err = deleteMessages(ctx, api, ch, found)
	return err
}

// countingReader counts the bytes read through it, so an encrypting stream upload
// can report the plaintext size after the whole stream has been consumed.
type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	m, err := c.r.Read(p)
	c.n += int64(m)
	return m, err
}

// drainChunkToTemp reads up to chunkSize bytes from r into a fresh 0600 temp under
// the state staging dir, teeing into the whole-object hasher and a per-part hasher.
// eof reports that the stream ended within this chunk (a short read or exact EOF).
func drainChunkToTemp(r io.Reader, chunkSize int64, whole io.Writer) (tmpPath string, n int64, partSHA string, eof bool, err error) {
	stageDir := filepath.Join(getStateDir(), "staging")
	if err = os.MkdirAll(stageDir, 0700); err != nil {
		return
	}
	f, err := os.CreateTemp(stageDir, "chunk-*.mtps")
	if err != nil {
		return
	}
	tmpPath = f.Name()
	ph := sha256.New()
	n, cerr := io.CopyN(io.MultiWriter(f, whole, ph), r, chunkSize)
	if cErr := f.Close(); cErr != nil && cerr == nil {
		cerr = cErr
	}
	if cerr == io.EOF {
		eof = true
	} else if cerr != nil {
		_ = os.Remove(tmpPath)
		err = cerr
		return
	}
	if n < chunkSize {
		eof = true
	}
	partSHA = hex.EncodeToString(ph.Sum(nil))
	return
}

// uploadStream stores a stream of unknown length as part documents plus a manifest,
// the same on-wire shape as uploadLargeFile, so download/verify/delete treat it
// identically. It chunks the reader at cfgChunkSize() through bounded temp files
// (so the gotd unknown-size path and its exact-multiple edge are never exercised),
// and returns the manifest message id, part count and total stored size. On any
// failure before the manifest lands it best-effort removes the orphan parts.
func uploadStream(ctx context.Context, api *tg.Client, u *uploader.Uploader, peer tg.InputPeerClass, r io.Reader, name, label, opid string, encrypted bool, plainSize func() int64) (manifestID int, partCount int, size int64, err error) {
	var posted []int
	defer func() {
		if err != nil && !errors.Is(err, errManifestUnknown) {
			rollbackParts(ctx, api, peer, posted)
		}
	}()

	r, release := interruptible(ctx, r)
	defer release()

	chunkSize := cfgChunkSize()
	whole := sha256.New()
	var parts []manifestPart
	var total int64
	idx := 0
	for {
		tmpPath, n, partSHA, eof, derr := drainChunkToTemp(r, chunkSize, whole)
		if derr != nil {
			return 0, 0, 0, fmt.Errorf("read stream chunk %d: %w", idx, derr)
		}
		if n == 0 && idx == 0 {
			_ = os.Remove(tmpPath)
			return 0, 0, 0, errEmptyObject
		}
		if n == 0 && idx > 0 {
			// Stream ended exactly on a chunk boundary: no trailing empty part.
			_ = os.Remove(tmpPath)
			break
		}
		partName := fmt.Sprintf("%s.part%04d", name, idx)
		inFile, upErr := u.FromPath(ctx, tmpPath)
		if upErr != nil {
			_ = os.Remove(tmpPath)
			return 0, 0, 0, fmt.Errorf("upload part %d of %s: %w", idx+1, name, upErr)
		}
		capm := map[string]any{"part": true, "index": idx, "name": name, "sha256": partSHA, "size": n}
		id, sendErr := sendDoc(ctx, api, peer, inFile, partName, capm)
		_ = os.Remove(tmpPath)
		if sendErr != nil {
			return 0, 0, 0, fmt.Errorf("send part %d of %s: %w", idx+1, name, sendErr)
		}
		posted = append(posted, id)
		parts = append(parts, manifestPart{Index: idx, MessageID: id, SHA256: partSHA, Size: n})
		total += n
		if opid != "" {
			updateProgress(opid, fmt.Sprintf("telegram: %s part %d", name, idx+1), name, 50)
		}
		idx++
		if eof {
			break
		}
	}

	wholeSHA := hex.EncodeToString(whole.Sum(nil))
	m := fileManifest{Name: name, Size: total, SHA256: wholeSHA, Parts: parts}
	var extra map[string]any
	if encrypted {
		extra = map[string]any{"encrypted": true, "orig_name": name, "plain_size": plainSize()}
	}
	manifestID, err = storeManifest(ctx, api, u, peer, m, label, extra)
	if err != nil {
		return 0, 0, 0, err
	}
	return manifestID, idx, total, nil
}

// streamManifest reassembles a multi-part object straight into w (no temp file),
// fetching each part in order, verifying the part sha256 and the whole-file sha256.
// Bytes are written to w as they arrive, so a mismatch surfaces after some output
// has already been produced: the caller's contract (a non-zero exit means discard)
// covers that. Used by download --stdout.
func streamManifest(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, m fileManifest, w io.Writer) error {
	parts := append([]manifestPart(nil), m.Parts...)
	sort.Slice(parts, func(i, j int) bool { return parts[i].Index < parts[j].Index })
	whole := sha256.New()
	for _, p := range parts {
		doc, _, err := getDocByRef(ctx, api, peer, p.MessageID)
		if err != nil {
			return fmt.Errorf("fetch part %d (msg %d): %w", p.Index, p.MessageID, err)
		}
		ph := sha256.New()
		loc := &tg.InputDocumentFileLocation{ID: doc.ID, AccessHash: doc.AccessHash, FileReference: doc.FileReference}
		if _, err := downloader.NewDownloader().WithPartSize(cfgPartSize()).Download(api, loc).Stream(ctx, io.MultiWriter(w, whole, ph)); err != nil {
			return fmt.Errorf("download part %d: %w", p.Index, err)
		}
		if got := hex.EncodeToString(ph.Sum(nil)); got != p.SHA256 {
			return fmt.Errorf("part %d: got %s want %s: %w", p.Index, got, p.SHA256, errSHAMismatch)
		}
	}
	if got := hex.EncodeToString(whole.Sum(nil)); got != m.SHA256 {
		return fmt.Errorf("whole-file: got %s want %s: %w", got, m.SHA256, errSHAMismatch)
	}
	return nil
}

// verifyManifest streams every part of a multi-part object into a hasher (no disk),
// checks each part's sha256 and the whole-file sha256, and reports whether the
// stored object is intact.
func verifyManifest(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, m fileManifest) (ok bool, computedSHA string, err error) {
	parts := append([]manifestPart(nil), m.Parts...)
	sort.Slice(parts, func(i, j int) bool { return parts[i].Index < parts[j].Index })
	whole := sha256.New()
	for _, p := range parts {
		doc, _, err := getDocByRef(ctx, api, peer, p.MessageID)
		if err != nil {
			return false, "", err
		}
		ph := sha256.New()
		loc := &tg.InputDocumentFileLocation{ID: doc.ID, AccessHash: doc.AccessHash, FileReference: doc.FileReference}
		if _, err := downloader.NewDownloader().WithPartSize(cfgPartSize()).Download(api, loc).Stream(ctx, io.MultiWriter(whole, ph)); err != nil {
			return false, "", err
		}
		if hex.EncodeToString(ph.Sum(nil)) != p.SHA256 {
			return false, hex.EncodeToString(whole.Sum(nil)), nil
		}
	}
	computedSHA = hex.EncodeToString(whole.Sum(nil))
	return computedSHA == m.SHA256, computedSHA, nil
}

// errEmptyObject refuses a zero-byte object up front: Telegram accepts a document of at
// least one part, so the upload would only fail later with an opaque server error.
var errEmptyObject = errors.New("nothing to store: Telegram cannot hold a zero-byte object (encrypting it makes it non-empty)")

// errManifestParse marks a manifest that was fetched but is not valid JSON.
var errManifestParse = errors.New("manifest is not valid JSON")

// maxManifestBytes caps the manifest document streamed into memory, so a tampered or
// oversized manifest (a shared channel is attacker-writable) cannot exhaust RAM. A
// real manifest, even for a multi-terabyte object, is only a few MB of JSON, so this
// is far beyond any legitimate need.
const maxManifestBytes = 64 << 20

// cappedWriter buffers up to maxManifestBytes and then fails, so streaming a manifest
// cannot grow the buffer without bound.
type cappedWriter struct {
	buf bytes.Buffer
	n   int64
}

func (c *cappedWriter) Write(p []byte) (int, error) {
	if c.n+int64(len(p)) > maxManifestBytes {
		return 0, fmt.Errorf("manifest exceeds %d bytes", maxManifestBytes)
	}
	c.n += int64(len(p))
	return c.buf.Write(p)
}

// manifestFromDoc streams a manifest document's JSON body (bounded) and parses it.
func manifestFromDoc(ctx context.Context, api *tg.Client, doc *tg.Document) (fileManifest, error) {
	var cw cappedWriter
	loc := &tg.InputDocumentFileLocation{ID: doc.ID, AccessHash: doc.AccessHash, FileReference: doc.FileReference}
	if _, err := downloader.NewDownloader().Download(api, loc).Stream(ctx, &cw); err != nil {
		return fileManifest{}, err
	}
	var m fileManifest
	if err := json.Unmarshal(cw.buf.Bytes(), &m); err != nil {
		return fileManifest{}, fmt.Errorf("%w: %w", errManifestParse, err)
	}
	return m, nil
}

// downloadManifest reassembles a multi-part object: it fetches every part in
// order, appends it to a temp file while verifying the part's sha256, checks the
// whole-file sha256, and only then renames onto outPath. A failure at any point
// leaves no file at outPath.
func downloadManifest(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, m fileManifest, outPath, opid string) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0700); err != nil {
		return err
	}
	// Reassemble into a unique 0600 temp, then rename: avoids the predictable-name
	// symlink-clobber that os.Create would allow, and the output inherits 0600.
	of, err := os.CreateTemp(filepath.Dir(outPath), "part-*.mtps")
	if err != nil {
		return err
	}
	tmp := of.Name()
	cleanup := func() {
		of.Close()
		_ = os.Remove(tmp)
	}

	parts := append([]manifestPart(nil), m.Parts...)
	sort.Slice(parts, func(i, j int) bool { return parts[i].Index < parts[j].Index })

	whole := sha256.New()
	for n, p := range parts {
		doc, _, err := getDocByRef(ctx, api, peer, p.MessageID)
		if err != nil {
			cleanup()
			return fmt.Errorf("fetch part %d (msg %d): %w", p.Index, p.MessageID, err)
		}
		ph := sha256.New()
		loc := &tg.InputDocumentFileLocation{ID: doc.ID, AccessHash: doc.AccessHash, FileReference: doc.FileReference}
		if _, err := downloader.NewDownloader().WithPartSize(cfgPartSize()).Download(api, loc).Stream(ctx, io.MultiWriter(of, whole, ph)); err != nil {
			cleanup()
			return fmt.Errorf("download part %d: %w", p.Index, err)
		}
		if got := hex.EncodeToString(ph.Sum(nil)); got != p.SHA256 {
			cleanup()
			return fmt.Errorf("part %d: got %s want %s: %w", p.Index, got, p.SHA256, errSHAMismatch)
		}
		if opid != "" {
			updateProgress(opid, fmt.Sprintf("telegram: %s part %d/%d", m.Name, n+1, len(parts)), m.Name, int(float64(n+1)/float64(len(parts))*95))
		}
	}
	if err := of.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if got := hex.EncodeToString(whole.Sum(nil)); got != m.SHA256 {
		_ = os.Remove(tmp)
		return fmt.Errorf("whole-file: got %s want %s: %w", got, m.SHA256, errSHAMismatch)
	}
	if err := os.Rename(tmp, outPath); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
