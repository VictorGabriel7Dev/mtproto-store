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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/telegram/query/dialogs"
	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
)

// Default credentials emulate the official Telegram Desktop client, which keeps
// sessions stable and avoids logout conflicts with other clients. Override with
// MTPROTO_STORE_API_ID / MTPROTO_STORE_API_HASH to use your own credentials from
// https://my.telegram.org (see README for the Terms of Service note).
const (
	defaultAppID   = 2040
	defaultAppHash = "b18441a1ff607e10a989891a5462e627"
)

// version and commit are stamped at build time via -ldflags "-X main.version=... -X
// main.commit=...". They stay at these defaults for a plain `go build`.
var (
	version = "dev"
	commit  = "none"
)

func appCreds() (int, string) {
	id := defaultAppID
	if v := os.Getenv("MTPROTO_STORE_API_ID"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			id = n
		}
	}
	hash := defaultAppHash
	if v := os.Getenv("MTPROTO_STORE_API_HASH"); v != "" {
		hash = v
	}
	return id, hash
}

// storeTag is the suffix that marks (and finds) this tool's private storage
// channels, so it can reuse its own and never touch unrelated ones. Override with
// MTPROTO_STORE_TAG (a host application sets its own tag to isolate its channels).
func storeTag() string {
	if v := strings.TrimSpace(os.Getenv("MTPROTO_STORE_TAG")); v != "" {
		return v
	}
	return "MTPS"
}

// uploadLabel is an optional human-readable name for the items of one upload, set by
// the host in MTPROTO_STORE_LABEL. It is stored as "label" in each item's caption
// metadata and comes back in list-remote, so a host can show a friendly name without
// encoding it into the file name. An environment variable (not a flag) keeps older
// binaries working: they ignore it instead of misreading an unknown argument.
// Capped at 128 characters so the caption stays well under Telegram's limit.
func uploadLabel() string {
	label := []rune(strings.TrimSpace(os.Getenv("MTPROTO_STORE_LABEL")))
	if len(label) > 128 {
		label = label[:128]
	}
	return string(label)
}

type AuthStaging struct {
	Phone         string `json:"phone"`
	PhoneCodeHash string `json:"phone_code_hash"`
}

type TelegramDest struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Title        string `json:"title"`
	ChannelID    string `json:"channel_id"`
	ChannelRawID int64  `json:"channel_raw_id,omitempty"`
	AccessHash   int64  `json:"access_hash,omitempty"`
	ChannelTitle string `json:"channel_title"`
	UserID       int64  `json:"user_id,omitempty"`
	UserName     string `json:"user_name,omitempty"`
	UserPhone    string `json:"user_phone,omitempty"`
	CreatedAt    string `json:"created_at,omitempty"`
}

func getStateDir() string {
	if s := os.Getenv("MTPROTO_STORE_STATE"); s != "" {
		return s
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return filepath.Join(h, ".mtproto-store")
	}
	return ".mtproto-store"
}

func getSessionPath() string {
	return filepath.Join(getStateDir(), "creds", "telegram.session")
}

func getStagingPath() string {
	return filepath.Join(getStateDir(), "staging", "tg_auth.json")
}

func getDestPath() string {
	return filepath.Join(getStateDir(), "dests", "telegram.json")
}

func normalizePhone(p string) string {
	var sb strings.Builder
	for _, r := range p {
		if r >= '0' && r <= '9' {
			sb.WriteRune(r)
		}
	}
	res := sb.String()
	res = strings.TrimPrefix(res, "00")
	return res
}

// stdoutClaimed guards the "exactly one JSON object on stdout" contract: the first
// printJSON wins and any later call is a no-op, so a result can never be followed by
// a second object (e.g. a teardown error after a success was already reported).
var stdoutClaimed bool

func printJSON(v any) {
	if stdoutClaimed {
		return
	}
	stdoutClaimed = true
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

// exitFailed is set whenever an error object is printed, so main can exit with a
// non-zero status: a host that checks $? can then distinguish failure from success
// (the single JSON object on stdout stays the authoritative result either way).
var exitFailed bool

func printError(code, msg string) {
	exitFailed = true
	printJSON(map[string]any{
		"ok":      false,
		"code":    code,
		"message": msg,
	})
}

// printErrStderr reports an error on stderr (not stdout) and sets exitFailed, for the
// streaming modes whose stdout IS the payload: a JSON object on stdout would corrupt
// the stream, so the error goes to stderr and the non-zero exit tells the consumer to
// discard whatever bytes it read.
func printErrStderr(code, msg string) {
	exitFailed = true
	enc := json.NewEncoder(os.Stderr)
	enc.SetIndent("", "  ")
	_ = enc.Encode(map[string]any{"ok": false, "code": code, "message": msg})
}

// cmdErr tags an error with the JSON error code to emit for it. An error that
// bubbles out of client.Run WITHOUT this tag is a connect/transport failure and is
// reported as ERR_CLIENT; a tagged error carries its command-specific code instead.
type cmdErr struct {
	code string
	err  error
}

func (e *cmdErr) Error() string { return e.err.Error() }
func (e *cmdErr) Unwrap() error { return e.err }

func fail(code string, err error) error { return &cmdErr{code: code, err: err} }

// emitRunError prints the JSON error for an error returned by client.Run: the tagged
// command code when present, otherwise ERR_CLIENT (the connection could not be made).
// If a result was already printed inside the callback, the operation completed and a
// teardown error (such as the session being de-authorized after a successful upload)
// is not reported again: the contract is exactly one JSON object on stdout.
func emitRunError(err error) {
	if stdoutClaimed {
		return
	}
	var ce *cmdErr
	if errors.As(err, &ce) {
		printError(ce.code, ce.err.Error())
	} else {
		printError("ERR_CLIENT", err.Error())
	}
}

func generateRandomChannelName() string {
	tag := storeTag()
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	mode := rng.Intn(3)
	switch mode {
	case 0:
		animals := []string{"Cat", "Dog", "Fox", "Bear", "Wolf", "Owl", "Hawk", "Lion", "Tiger", "Panda"}
		sounds := []string{"meow", "bark", "roar", "chirp", "howl", "growl", "purr", "whistle"}
		return fmt.Sprintf("%s_%s_%s", animals[rng.Intn(len(animals))], sounds[rng.Intn(len(sounds))], tag)
	case 1:
		num := 10000000 + rng.Int63n(90000000)
		return fmt.Sprintf("%d_%s", num, tag)
	default:
		letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		var b strings.Builder
		for i := 0; i < 6; i++ {
			b.WriteByte(letters[rng.Intn(len(letters))])
		}
		sep := "_"
		if rng.Intn(2) == 1 {
			sep = "-"
		}
		return fmt.Sprintf("%s%s%s", b.String(), sep, tag)
	}
}

func isStoreChannel(title string) bool {
	return strings.HasSuffix(strings.TrimSpace(title), storeTag())
}

func createClient() (*telegram.Client, error) {
	sessPath := getSessionPath()
	if err := os.MkdirAll(filepath.Dir(sessPath), 0700); err != nil {
		return nil, err
	}
	storage := &session.FileStorage{Path: sessPath}

	opts := telegram.Options{
		SessionStorage: storage,
		Device:         telegram.DeviceTDesktopWindows(),
		Resolver:       telegram.TDesktopResolver(),
		Middlewares:    clientMiddlewares(),
	}
	id, hash := appCreds()
	return telegram.NewClient(id, hash, opts), nil
}

// findChannelInDialogs walks every dialog, paginating the whole list so nothing is
// capped at a single page, and returns the first channel for which match reports
// true (nil, nil if none matched).
func findChannelInDialogs(ctx context.Context, api *tg.Client, match func(*tg.Channel) bool) (*tg.Channel, error) {
	iter := dialogs.NewQueryBuilder(api).GetDialogs().BatchSize(100).Iter()
	for iter.Next(ctx) {
		e := iter.Value()
		ipc, ok := e.Peer.(*tg.InputPeerChannel)
		if !ok {
			continue
		}
		ch, ok := e.Entities.Channel(ipc.ChannelID)
		if !ok {
			continue
		}
		if match(ch) {
			return ch, nil
		}
	}
	return nil, iter.Err()
}

func findStorageChannel(ctx context.Context, api *tg.Client) (*tg.Channel, error) {
	return findChannelInDialogs(ctx, api, func(ch *tg.Channel) bool {
		return isStoreChannel(ch.Title)
	})
}

func saveDestConfig(ch *tg.Channel, user *tg.User) error {
	fullID := fmt.Sprintf("-100%d", ch.ID)
	dest := TelegramDest{
		ID:           "telegram",
		Type:         "telegram",
		Title:        "Telegram Storage",
		ChannelID:    fullID,
		ChannelRawID: ch.ID,
		AccessHash:   ch.AccessHash,
		ChannelTitle: ch.Title,
		CreatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if user != nil {
		dest.UserID = user.ID
		dest.UserName = user.FirstName
		dest.UserPhone = user.Phone
	}
	data, err := json.MarshalIndent(dest, "", "  ")
	if err != nil {
		return err
	}
	p := getDestPath()
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0600)
}

func loadDestConfig() (*TelegramDest, error) {
	p := getDestPath()
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var d TelegramDest
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, err
	}
	return &d, nil
}

func updateProgress(opid, phase, item string, percent int) {
	if opid == "" {
		return
	}
	dir := filepath.Join(getStateDir(), "logs")
	_ = os.MkdirAll(dir, 0700)
	f := filepath.Join(dir, fmt.Sprintf("progress-%s.json", opid))
	m := map[string]any{
		"opid":    opid,
		"percent": percent,
		"phase":   phase,
		"item":    item,
		"done":    percent >= 100,
	}
	data, err := json.Marshal(m)
	if err == nil {
		_ = os.WriteFile(f, data, 0600)
	}
}

func parseChannelInputPeer(dest *TelegramDest, destID string, ctx context.Context, api *tg.Client) (tg.InputPeerClass, error) {
	if dest != nil && dest.ChannelRawID != 0 && dest.AccessHash != 0 {
		return &tg.InputPeerChannel{
			ChannelID:  dest.ChannelRawID,
			AccessHash: dest.AccessHash,
		}, nil
	}

	var targetID int64
	cleanID := strings.TrimPrefix(destID, "-100")
	cleanID = strings.TrimPrefix(cleanID, "-")
	if id, err := strconv.ParseInt(cleanID, 10, 64); err == nil && id > 0 {
		targetID = id
	}

	// Discovery fallback: paginate the whole dialog list (no 100-dialog cap),
	// preferring an exact id match (--dest), else the first channel whose title
	// carries the store tag.
	iter := dialogs.NewQueryBuilder(api).GetDialogs().BatchSize(100).Iter()
	var matched *tg.Channel
	for iter.Next(ctx) {
		e := iter.Value()
		ipc, ok := e.Peer.(*tg.InputPeerChannel)
		if !ok {
			continue
		}
		ch, ok := e.Entities.Channel(ipc.ChannelID)
		if !ok {
			continue
		}
		if targetID != 0 && ch.ID == targetID {
			matched = ch
			break
		}
		if isStoreChannel(ch.Title) && matched == nil {
			matched = ch
		}
	}
	if err := iter.Err(); err != nil {
		return nil, err
	}

	if matched != nil {
		// Preserve any user fields already saved: rebuilding the dest with a nil
		// user would wipe UserID/UserName/UserPhone on every fallback save.
		var u *tg.User
		if prev, _ := loadDestConfig(); prev != nil && prev.UserID != 0 {
			u = &tg.User{ID: prev.UserID, FirstName: prev.UserName, Phone: prev.UserPhone}
		}
		_ = saveDestConfig(matched, u)
		return &tg.InputPeerChannel{
			ChannelID:  matched.ID,
			AccessHash: matched.AccessHash,
		}, nil
	}

	return nil, errors.New("storage channel not found")
}

func computeSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// extractMsgID pulls the new message id out of a SendMedia result, tolerating
// both *tg.Updates and *tg.UpdatesCombined; 0 means it could not be resolved.
func extractMsgID(res tg.UpdatesClass) int {
	var ups []tg.UpdateClass
	switch u := res.(type) {
	case *tg.Updates:
		ups = u.Updates
	case *tg.UpdatesCombined:
		ups = u.Updates
	default:
		return 0
	}
	for _, update := range ups {
		if m, ok := update.(*tg.UpdateNewChannelMessage); ok {
			if msg, ok := m.Message.(*tg.Message); ok {
				return msg.ID
			}
		}
	}
	return 0
}

// getDocByRef fetches the document and parsed caption metadata for one message id
// in the channel.
func getDocByRef(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, msgID int) (*tg.Document, map[string]any, error) {
	inputChannel, ok := peer.(*tg.InputPeerChannel)
	if !ok {
		return nil, nil, errors.New("invalid channel peer")
	}
	res, err := api.ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{
		Channel: &tg.InputChannel{ChannelID: inputChannel.ChannelID, AccessHash: inputChannel.AccessHash},
		ID:      []tg.InputMessageClass{&tg.InputMessageID{ID: msgID}},
	})
	if err != nil {
		return nil, nil, err
	}
	mod, ok := res.AsModified()
	if !ok {
		return nil, nil, fmt.Errorf("message %d not found", msgID)
	}
	for _, mClass := range mod.GetMessages() {
		msg, ok := mClass.(*tg.Message)
		if !ok {
			continue
		}
		mediaDoc, ok := msg.Media.(*tg.MessageMediaDocument)
		if !ok {
			continue
		}
		if doc, ok := mediaDoc.Document.(*tg.Document); ok {
			var meta map[string]any
			_ = json.Unmarshal([]byte(msg.Message), &meta)
			return doc, meta, nil
		}
	}
	return nil, nil, fmt.Errorf("message %d does not contain a document", msgID)
}

// expectedSHA pulls the stored sha256 out of caption metadata, "" if absent.
func expectedSHA(meta map[string]any) string {
	if meta != nil {
		if s, ok := meta["sha256"].(string); ok {
			return s
		}
	}
	return ""
}

// docFileName returns a document's filename attribute, "" if it has none.
func docFileName(doc *tg.Document) string {
	for _, attr := range doc.Attributes {
		if fn, ok := attr.(*tg.DocumentAttributeFilename); ok {
			return fn.FileName
		}
	}
	return ""
}

// eachStoredDoc walks every document message in the channel, paginating the whole
// history so nothing is capped at a single page, and calls fn for each document.
func eachStoredDoc(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, fn func(msgID, date int, doc *tg.Document, meta map[string]any)) error {
	offsetID := 0
	for {
		history, err := api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
			Peer:     peer,
			Limit:    100,
			OffsetID: offsetID,
		})
		if err != nil {
			return err
		}
		mod, ok := history.AsModified()
		if !ok {
			return nil
		}
		msgs := mod.GetMessages()
		if len(msgs) == 0 {
			return nil
		}
		lowest := 0
		for _, mClass := range msgs {
			if id := mClass.GetID(); lowest == 0 || id < lowest {
				lowest = id
			}
			msg, ok := mClass.(*tg.Message)
			if !ok {
				continue
			}
			mediaDoc, ok := msg.Media.(*tg.MessageMediaDocument)
			if !ok {
				continue
			}
			doc, ok := mediaDoc.Document.(*tg.Document)
			if !ok {
				continue
			}
			var meta map[string]any
			_ = json.Unmarshal([]byte(msg.Message), &meta)
			fn(msg.ID, msg.Date, doc, meta)
		}
		if len(msgs) < 100 || lowest == 0 || (offsetID != 0 && lowest >= offsetID) {
			return nil
		}
		offsetID = lowest
	}
}

// Subcommand Handlers

func cmdSendCode(phone string) {
	phone = normalizePhone(phone)
	if phone == "" {
		printError("ERR_INVALID_PHONE", "Phone number is required")
		return
	}
	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	err = client.Run(ctx, func(ctx context.Context) error {
		// Never call SendCode on an already-authorized session: Telegram treats it as
		// a fresh login and de-authorizes the active session. Check first and stop.
		if st, e := client.Auth().Status(ctx); e == nil && st != nil && st.Authorized {
			printJSON(map[string]any{
				"ok":                 true,
				"phone":              phone,
				"already_authorized": true,
			})
			return nil
		}
		res, err := client.Auth().SendCode(ctx, phone, auth.SendCodeOptions{})
		if err != nil {
			return fail("ERR_SEND_CODE", err)
		}
		var codeHash string
		switch v := res.(type) {
		case *tg.AuthSentCode:
			codeHash = v.PhoneCodeHash
		case *tg.AuthSentCodeSuccess:
			// A code was auto-confirmed via another logged-in session; treat as done.
			printJSON(map[string]any{
				"ok":                 true,
				"phone":              phone,
				"already_authorized": true,
			})
			return nil
		default:
			return fail("ERR_SEND_CODE", fmt.Errorf("unexpected send code response: %T", res))
		}

		staging := AuthStaging{
			Phone:         phone,
			PhoneCodeHash: codeHash,
		}
		sData, _ := json.Marshal(staging)
		_ = os.MkdirAll(filepath.Dir(getStagingPath()), 0700)
		_ = os.WriteFile(getStagingPath(), sData, 0600)

		printJSON(map[string]any{
			"ok":              true,
			"phone":           phone,
			"phone_code_hash": codeHash,
		})
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

func cmdSignIn(phone, code, password string) {
	phone = normalizePhone(phone)
	var codeHash string
	if data, err := os.ReadFile(getStagingPath()); err == nil {
		var s AuthStaging
		if json.Unmarshal(data, &s) == nil {
			if phone == "" {
				phone = s.Phone
			}
			codeHash = s.PhoneCodeHash
		}
	}
	if phone == "" || code == "" {
		printError("ERR_INVALID_ARGS", "Phone and login code are required")
		return
	}

	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	err = client.Run(ctx, func(ctx context.Context) error {
		_, err := client.Auth().SignIn(ctx, phone, code, codeHash)
		if err != nil {
			if errors.Is(err, auth.ErrPasswordAuthNeeded) {
				if password == "" {
					// ok:false, so exit non-zero like every other failure; the host
					// re-runs sign-in with --password after reading this code.
					exitFailed = true
					printJSON(map[string]any{
						"ok":      false,
						"code":    "2FA_REQUIRED",
						"message": "Two-factor authentication password required",
					})
					return nil
				}
				if _, pErr := client.Auth().Password(ctx, password); pErr != nil {
					return fail("ERR_SIGN_IN", pErr)
				}
			} else {
				return fail("ERR_SIGN_IN", err)
			}
		}

		// Clean staging
		_ = os.Remove(getStagingPath())

		status, _ := client.Auth().Status(ctx)
		var userMap map[string]any
		if status != nil && status.User != nil {
			u := status.User
			userMap = map[string]any{
				"id":         u.ID,
				"first_name": u.FirstName,
				"username":   u.Username,
				"phone":      u.Phone,
			}
		}

		// Auto-detect existing channel
		var channelMap any
		if ch, _ := findStorageChannel(ctx, client.API()); ch != nil {
			var u *tg.User
			if status != nil {
				u = status.User
			}
			_ = saveDestConfig(ch, u)
			channelMap = map[string]any{
				"id":    fmt.Sprintf("-100%d", ch.ID),
				"title": ch.Title,
			}
		}

		printJSON(map[string]any{
			"ok":      true,
			"user":    userMap,
			"channel": channelMap,
		})
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

func cmdCheckAuth() {
	sessPath := getSessionPath()
	if fi, err := os.Stat(sessPath); err != nil || fi.Size() == 0 {
		printJSON(map[string]any{
			"ok":      true,
			"is_auth": false,
		})
		return
	}

	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = client.Run(ctx, func(ctx context.Context) error {
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			printJSON(map[string]any{
				"ok":      true,
				"is_auth": false,
			})
			return nil
		}

		u := status.User
		var userMap map[string]any
		if u != nil {
			userMap = map[string]any{
				"id":         u.ID,
				"first_name": u.FirstName,
				"username":   u.Username,
				"phone":      u.Phone,
			}
		}

		var channelMap any
		ch, _ := findStorageChannel(ctx, client.API())
		if ch != nil {
			_ = saveDestConfig(ch, u)
			channelMap = map[string]any{
				"id":    fmt.Sprintf("-100%d", ch.ID),
				"title": ch.Title,
			}
		} else if dest, _ := loadDestConfig(); dest != nil && dest.ChannelID != "" {
			channelMap = map[string]any{
				"id":    dest.ChannelID,
				"title": dest.ChannelTitle,
			}
		}

		printJSON(map[string]any{
			"ok":      true,
			"is_auth": true,
			"user":    userMap,
			"channel": channelMap,
		})
		return nil
	})
	if err != nil {
		// The callback never returns a non-nil error (it prints is_auth:false on
		// a Status failure), so any error here is a connect/transport failure.
		printError("ERR_CLIENT", err.Error())
	}
}

func getChannelByInput(ctx context.Context, api *tg.Client, rawID, accessHash int64) *tg.Channel {
	res, err := api.ChannelsGetChannels(ctx, []tg.InputChannelClass{
		&tg.InputChannel{ChannelID: rawID, AccessHash: accessHash},
	})
	if err != nil {
		return nil
	}
	for _, chat := range res.GetChats() {
		if ch, ok := chat.(*tg.Channel); ok {
			return ch
		}
	}
	return nil
}

func resolveChannelByID(ctx context.Context, api *tg.Client, idStr string) *tg.Channel {
	clean := strings.TrimPrefix(strings.TrimSpace(idStr), "-100")
	clean = strings.TrimPrefix(clean, "-")
	want, err := strconv.ParseInt(clean, 10, 64)
	if err != nil || want <= 0 {
		return nil
	}
	ch, _ := findChannelInDialogs(ctx, api, func(c *tg.Channel) bool { return c.ID == want })
	return ch
}

func cmdInitStorage(customTitle, channelIDArg string) {
	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	err = client.Run(ctx, func(ctx context.Context) error {
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			printError("ERR_NOT_AUTH", "Not authenticated with Telegram")
			return nil
		}
		api := client.API()

		emit := func(c *tg.Channel, key string) {
			_ = saveDestConfig(c, status.User)
			printJSON(map[string]any{
				"ok": true,
				"channel": map[string]any{
					"id":    fmt.Sprintf("-100%d", c.ID),
					"title": c.Title,
				},
				key: true,
			})
		}

		// explicit pin by id (--channel-id): the user/host chooses the channel outright
		if strings.TrimSpace(channelIDArg) != "" {
			c := resolveChannelByID(ctx, api, channelIDArg)
			if c == nil {
				printError("ERR_INIT_STORAGE", "channel id not found among your dialogs")
				return nil
			}
			emit(c, "reused")
			return nil
		}

		// saved destination first: robust to a channel rename (a title scan would miss it)
		if dest, _ := loadDestConfig(); dest != nil && dest.ChannelRawID != 0 && dest.AccessHash != 0 {
			if c := getChannelByInput(ctx, api, dest.ChannelRawID, dest.AccessHash); c != nil {
				emit(c, "reused")
				return nil
			}
		}

		// then auto-detect an existing channel by title
		if ch, _ := findStorageChannel(ctx, api); ch != nil {
			emit(ch, "reused")
			return nil
		}

		// finally, create one
		title := strings.TrimSpace(customTitle)
		if title == "" {
			title = generateRandomChannelName()
		} else if !strings.HasSuffix(title, storeTag()) {
			title = title + "_" + storeTag()
		}

		updates, err := api.ChannelsCreateChannel(ctx, &tg.ChannelsCreateChannelRequest{
			Broadcast: true,
			Title:     title,
			About:     "Private storage",
		})
		if err != nil {
			return fail("ERR_INIT_STORAGE", err)
		}

		var createdChannel *tg.Channel
		if u, ok := updates.(*tg.Updates); ok {
			for _, chat := range u.Chats {
				if c, ok := chat.(*tg.Channel); ok {
					createdChannel = c
					break
				}
			}
		}

		if createdChannel == nil {
			return fail("ERR_INIT_STORAGE", errors.New("failed to retrieve created channel details"))
		}

		emit(createdChannel, "created")
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

func cmdBotLogin(token string) {
	if strings.TrimSpace(token) == "" {
		printError("ERR_INVALID_ARGS", "--token <bot_token> is required")
		return
	}
	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	err = client.Run(ctx, func(ctx context.Context) error {
		au, err := client.Auth().Bot(ctx, token)
		if err != nil {
			printError("ERR_SIGN_IN", err.Error())
			return nil
		}
		userMap := map[string]any{}
		if u, ok := au.User.(*tg.User); ok {
			userMap = map[string]any{"id": u.ID, "first_name": u.FirstName, "username": u.Username}
		}
		printJSON(map[string]any{"ok": true, "is_auth": true, "bot": true, "user": userMap})
		return nil
	})
	if err != nil {
		printError("ERR_CLIENT", err.Error())
	}
}

func cmdUpload(destID, dir, opid string) {
	if strings.TrimSpace(dir) == "" {
		printError("ERR_INVALID_ARGS", "--dir <path> is required")
		return
	}
	if err := validateTransferConfig(); err != nil {
		printError("ERR_INVALID_ARGS", err.Error())
		return
	}
	dest, _ := loadDestConfig()

	entries, err := os.ReadDir(dir)
	if err != nil {
		printError("ERR_NO_FILES", "No files found to upload in "+dir)
		return
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		// os.ReadDir includes dotfiles (filepath.Glob's "*" would skip them).
		files = append(files, filepath.Join(dir, e.Name()))
	}
	if len(files) == 0 {
		printError("ERR_NO_FILES", "No files found to upload in "+dir)
		return
	}

	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfgOpTimeout())
	defer cancel()

	err = client.Run(ctx, func(ctx context.Context) error {
		api := client.API()
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			printError("ERR_NOT_AUTH", "Not authenticated with Telegram")
			return nil
		}
		peer, err := parseChannelInputPeer(dest, destID, ctx, api)
		if err != nil {
			return fail("ERR_UPLOAD", err)
		}

		u := uploader.NewUploader(api).WithPartSize(cfgPartSize()).WithThreads(cfgThreads())
		uploaded := []map[string]any{}
		label := uploadLabel()
		totalFiles := len(files)

		// uploadOne stores a single file and returns its result entry (nil entry =
		// the path vanished or is a directory, silently skipped). Its encryption temp,
		// when any, is removed as soon as this file is done via the scoped defer, so a
		// batch never holds more than one ciphertext on disk at a time.
		uploadOne := func(idx int, filePath string) (map[string]any, error) {
			stat, err := os.Stat(filePath)
			if err != nil || stat.IsDir() {
				return nil, nil
			}
			fileName := filepath.Base(filePath)

			// Opt-in encryption: store the ciphertext and record the plaintext size in
			// meta (so a decrypting download reports the logical size). No plaintext
			// digest is stored: age authenticates the ciphertext, and a cleartext
			// plaintext hash in the caption would be a known-plaintext confirmation
			// oracle against the encryption.
			srcPath := filePath
			var extra map[string]any
			if ageEncryptEnabled() {
				encPath, plainSize, encErr := encryptFileToTemp(filePath)
				if encErr != nil {
					return nil, fail("ERR_ENCRYPT", encErr)
				}
				defer os.Remove(encPath)
				srcPath = encPath
				extra = map[string]any{
					"encrypted":  true,
					"orig_name":  fileName,
					"plain_size": plainSize,
				}
			}

			storedStat, err := os.Stat(srcPath)
			if err != nil {
				return nil, fail("ERR_UPLOAD", err)
			}
			storedSize := storedStat.Size()
			// The whole-object sha256 is the integrity anchor: an empty value would
			// make a split object impossible to download (the manifest check compares
			// against ""), so a hashing failure fails the upload instead of storing an
			// unverifiable object.
			checksum, shaErr := computeSHA256(srcPath)
			if shaErr != nil {
				return nil, fail("ERR_UPLOAD", fmt.Errorf("hash %s failed: %w", fileName, shaErr))
			}

			pct := int((float64(idx) / float64(totalFiles)) * 95)
			if pct < 5 {
				pct = 5
			}
			updateProgress(opid, fmt.Sprintf("telegram: %s", fileName), fileName, pct)

			// "size" is the stored (ciphertext, when encrypted) byte count, consistent
			// with list-remote and download; "plain_size" in meta carries the logical
			// size for an encrypted object.
			entry := map[string]any{
				"name":      fileName,
				"size":      storedSize,
				"sha256":    checksum,
				"encrypted": extra != nil,
			}

			// A file over the per-file ceiling is split into parts + a manifest; the
			// manifest's message id becomes its handle.
			if needsSplit(storedSize) {
				manifestID, partCount, err := uploadLargeFile(ctx, api, u, peer, srcPath, fileName, checksum, storedSize, label, opid, extra)
				if err != nil {
					return nil, fail("ERR_UPLOAD", err)
				}
				entry["message_id"] = manifestID
				entry["parts"] = partCount
				return entry, nil
			}

			uploadFile, err := u.FromPath(ctx, srcPath)
			if err != nil {
				return nil, fail("ERR_UPLOAD", fmt.Errorf("upload %s failed: %w", fileName, err))
			}

			metaMap := map[string]any{
				"name":      fileName,
				"size":      storedSize,
				"sha256":    checksum,
				"opid":      opid,
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			}
			if label != "" {
				metaMap["label"] = label
			}
			for k, v := range extra {
				metaMap[k] = v
			}

			msgID, err := sendDoc(ctx, api, peer, uploadFile, fileName, metaMap)
			if err != nil {
				return nil, fail("ERR_UPLOAD", fmt.Errorf("send media %s failed: %w", fileName, err))
			}
			entry["message_id"] = msgID
			return entry, nil
		}

		for idx, filePath := range files {
			entry, upErr := uploadOne(idx, filePath)
			if upErr != nil {
				// Report what already landed so the host can reconcile the partial
				// batch (the objects are live in the channel), then stop.
				exitFailed = true
				code := "ERR_UPLOAD"
				var ce *cmdErr
				if errors.As(upErr, &ce) {
					code = ce.code
				}
				printJSON(map[string]any{
					"ok":       false,
					"code":     code,
					"message":  upErr.Error(),
					"uploaded": uploaded,
				})
				return nil
			}
			if entry != nil {
				uploaded = append(uploaded, entry)
			}
		}

		updateProgress(opid, "telegram: upload complete", "", 100)

		printJSON(map[string]any{
			"ok":       true,
			"uploaded": uploaded,
		})
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

// cmdUploadStream stores whatever arrives on stdin as a single object (a manifest
// plus part documents, the same shape as a split file), so a producer can pipe an
// arbitrarily large stream straight in without staging the whole thing on disk. The
// result carries the manifest message id at the top level.
func cmdUploadStream(destID, name, opid string) {
	if strings.TrimSpace(name) == "" {
		printError("ERR_INVALID_ARGS", "--name <name> is required with --stdin")
		return
	}
	if err := validateTransferConfig(); err != nil {
		printError("ERR_INVALID_ARGS", err.Error())
		return
	}
	dest, _ := loadDestConfig()
	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfgOpTimeout())
	defer cancel()
	err = client.Run(ctx, func(ctx context.Context) error {
		api := client.API()
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			printError("ERR_NOT_AUTH", "Not authenticated with Telegram")
			return nil
		}
		peer, err := parseChannelInputPeer(dest, destID, ctx, api)
		if err != nil {
			return fail("ERR_UPLOAD", err)
		}
		u := uploader.NewUploader(api).WithPartSize(cfgPartSize()).WithThreads(cfgThreads())

		// Opt-in encryption: pipe stdin through age into the chunker. The whole-object
		// sha and the stored size are over the ciphertext; the plaintext size (read
		// through the counter) is recorded in meta.
		var src io.Reader = os.Stdin
		encrypted := false
		plainSize := func() int64 { return 0 }
		var encPr *io.PipeReader // non-nil when encrypting: lets us unblock the age goroutine
		var encErr error         // the age-side error, preferred (ERR_ENCRYPT) over a wrapped read error
		encDone := make(chan struct{})
		if ageEncryptEnabled() {
			recs, rErr := ageRecipients()
			if rErr != nil {
				return fail("ERR_ENCRYPT", rErr)
			}
			cr := &countingReader{r: os.Stdin}
			pr, pw := io.Pipe()
			encPr = pr
			go func() {
				defer close(encDone)
				w, wErr := age.Encrypt(pw, recs...)
				if wErr != nil {
					encErr = wErr
					_ = pw.CloseWithError(wErr)
					return
				}
				if _, cErr := io.Copy(w, cr); cErr != nil {
					encErr = cErr
					_ = w.Close()
					_ = pw.CloseWithError(cErr)
					return
				}
				if clErr := w.Close(); clErr != nil { // flush the age footer
					encErr = clErr
				}
				_ = pw.CloseWithError(encErr) // nil => normal EOF close
			}()
			src = pr
			encrypted = true
			plainSize = func() int64 { return cr.n }
		}

		manifestID, parts, size, upErr := uploadStream(ctx, api, u, peer, src, name, uploadLabel(), opid, encrypted, plainSize)
		if upErr != nil {
			if encPr != nil {
				// Unblock the age goroutine (may be stuck in pw.Write after the reader
				// stopped), then prefer the real encryption error if that was the cause.
				_ = encPr.CloseWithError(upErr)
				<-encDone
				if encErr != nil {
					return fail("ERR_ENCRYPT", encErr)
				}
			}
			return fail("ERR_UPLOAD", upErr)
		}
		updateProgress(opid, "telegram: upload complete", "", 100)
		printJSON(map[string]any{
			"ok":         true,
			"message_id": manifestID,
			"name":       name,
			"size":       size,
			"parts":      parts,
			"encrypted":  encrypted,
		})
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

func cmdListBackups(destID string) {
	dest, _ := loadDestConfig()

	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	err = client.Run(ctx, func(ctx context.Context) error {
		api := client.API()
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			printError("ERR_NOT_AUTH", "Not authenticated with Telegram")
			return nil
		}
		peer, err := parseChannelInputPeer(dest, destID, ctx, api)
		if err != nil {
			return fail("ERR_LIST", err)
		}

		backups := []map[string]any{}
		if err := eachStoredDoc(ctx, api, peer, func(msgID, date int, doc *tg.Document, meta map[string]any) {
			if isPartMeta(meta) {
				return // parts belong to a manifest; not listed as standalone objects
			}
			entry := map[string]any{
				"message_id": msgID,
				"name":       docFileName(doc),
				"size":       doc.Size,
				"date":       date,
				"meta":       meta,
			}
			// A manifest is shown as its logical object (original name/total size).
			if isManifestMeta(meta) {
				if n, ok := meta["name"].(string); ok {
					entry["name"] = n
				}
				if s, ok := meta["size"].(float64); ok {
					entry["size"] = int64(s)
				}
				if pc, ok := meta["part_count"].(float64); ok {
					entry["parts"] = int(pc)
				}
			}
			backups = append(backups, entry)
		}); err != nil {
			return fail("ERR_LIST", err)
		}

		printJSON(map[string]any{
			"ok":      true,
			"backups": backups,
		})
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

func cmdDownload(destID, ref, outPath, opid string) {
	dest, _ := loadDestConfig()

	targetMsgID, err := strconv.Atoi(ref)
	if err != nil || targetMsgID <= 0 {
		printError("ERR_INVALID_REF", "Reference must be a positive message ID")
		return
	}
	if err := validateTransferConfig(); err != nil {
		printError("ERR_INVALID_ARGS", err.Error())
		return
	}

	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfgOpTimeout())
	defer cancel()

	err = client.Run(ctx, func(ctx context.Context) error {
		api := client.API()
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			printError("ERR_NOT_AUTH", "Not authenticated with Telegram")
			return nil
		}
		peer, err := parseChannelInputPeer(dest, destID, ctx, api)
		if err != nil {
			return fail("ERR_DOWNLOAD", err)
		}
		doc, meta, err := getDocByRef(ctx, api, peer, targetMsgID)
		if err != nil {
			return fail("ERR_DOWNLOAD", err)
		}

		// A manifest ref reassembles its parts; a single-file ref downloads directly.
		if isManifestMeta(meta) {
			m, err := manifestFromDoc(ctx, api, doc)
			if err != nil {
				return fail("ERR_DOWNLOAD", err)
			}
			encrypted := isEncryptedMeta(meta)
			target := outPath
			if encrypted {
				if !ageDecryptAvailable() {
					return fail("ERR_DECRYPT", errors.New("object is encrypted; set MTPROTO_STORE_AGE_PASSPHRASE or MTPROTO_STORE_AGE_IDENTITY"))
				}
				target = outPath + ".mtps-enc"
			}
			if err := downloadManifest(ctx, api, peer, m, target, opid); err != nil {
				if errors.Is(err, errSHAMismatch) {
					return fail("ERR_VERIFY", err)
				}
				return fail("ERR_DOWNLOAD", err)
			}
			if encrypted {
				// age authenticates the ciphertext: a wrong key or any tampering fails
				// decryptFile, so no separate plaintext digest check is needed.
				if err := decryptFile(target, outPath); err != nil {
					_ = os.Remove(target)
					return fail("ERR_DECRYPT", err)
				}
				_ = os.Remove(target)
			}
			printJSON(map[string]any{
				"ok":        true,
				"file":      outPath,
				"size":      m.Size,
				"verified":  true,
				"decrypted": encrypted,
				"sha256":    m.SHA256,
				"parts":     m.PartCount,
			})
			return nil
		}

		if err := os.MkdirAll(filepath.Dir(outPath), 0700); err != nil {
			return fail("ERR_DOWNLOAD", err)
		}
		// Download to a unique 0600 temp, verify, then rename: a failed or partial
		// transfer never leaves a corrupt file at outPath, the stored sha256 (when
		// present) is checked before the file is published, and the predictable-name
		// symlink-clobber that os.Create/ToPath would allow is avoided.
		tf, err := os.CreateTemp(filepath.Dir(outPath), "part-*.mtps")
		if err != nil {
			return fail("ERR_DOWNLOAD", err)
		}
		tmp := tf.Name()
		_ = tf.Close()
		loc := &tg.InputDocumentFileLocation{
			ID:            doc.ID,
			AccessHash:    doc.AccessHash,
			FileReference: doc.FileReference,
		}
		d := downloader.NewDownloader().WithPartSize(cfgPartSize())
		if _, err := d.Download(api, loc).WithThreads(cfgThreads()).ToPath(ctx, tmp); err != nil {
			_ = os.Remove(tmp)
			return fail("ERR_DOWNLOAD", fmt.Errorf("download failed: %w", err))
		}

		verified := false
		want := expectedSHA(meta)
		if want != "" {
			got, hErr := computeSHA256(tmp)
			if hErr != nil {
				_ = os.Remove(tmp)
				return fail("ERR_DOWNLOAD", hErr)
			}
			if got != want {
				_ = os.Remove(tmp)
				return fail("ERR_VERIFY", fmt.Errorf("sha256 mismatch: got %s, want %s", got, want))
			}
			verified = true
		}
		// Encrypted object: decrypt the verified ciphertext onto outPath; otherwise
		// publish the file directly. age authenticates the ciphertext, so a wrong key
		// or any tampering fails decryptFile (no separate plaintext digest needed).
		if isEncryptedMeta(meta) {
			if !ageDecryptAvailable() {
				_ = os.Remove(tmp)
				return fail("ERR_DECRYPT", errors.New("object is encrypted; set MTPROTO_STORE_AGE_PASSPHRASE or MTPROTO_STORE_AGE_IDENTITY"))
			}
			if err := decryptFile(tmp, outPath); err != nil {
				_ = os.Remove(tmp)
				return fail("ERR_DECRYPT", err)
			}
			_ = os.Remove(tmp)
			printJSON(map[string]any{
				"ok":        true,
				"file":      outPath,
				"size":      doc.Size,
				"verified":  true,
				"decrypted": true,
				"sha256":    want,
			})
			return nil
		}

		if err := os.Rename(tmp, outPath); err != nil {
			_ = os.Remove(tmp)
			return fail("ERR_DOWNLOAD", err)
		}

		printJSON(map[string]any{
			"ok":       true,
			"file":     outPath,
			"size":     doc.Size,
			"verified": verified,
			"sha256":   want,
		})
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

// cmdDownloadStream writes a stored object straight to stdout (reassembling and
// decrypting on the fly, no temp file), so a consumer can pipe it into tar/extract
// without staging it on disk. stdout carries the payload, so diagnostics go to
// stderr and a non-zero exit means "discard what you read". Bytes may already have
// been written when a late integrity check fails; the consumer's contract covers it.
func cmdDownloadStream(destID, ref, opid string) {
	dest, _ := loadDestConfig()
	targetMsgID, err := strconv.Atoi(ref)
	if err != nil || targetMsgID <= 0 {
		printErrStderr("ERR_INVALID_REF", "Reference must be a positive message ID")
		return
	}
	if err := validateTransferConfig(); err != nil {
		printErrStderr("ERR_INVALID_ARGS", err.Error())
		return
	}
	client, err := createClient()
	if err != nil {
		printErrStderr("ERR_CLIENT", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfgOpTimeout())
	defer cancel()
	err = client.Run(ctx, func(ctx context.Context) error {
		api := client.API()
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			return fail("ERR_NOT_AUTH", errors.New("not authenticated with Telegram"))
		}
		peer, err := parseChannelInputPeer(dest, destID, ctx, api)
		if err != nil {
			return fail("ERR_DOWNLOAD", err)
		}
		doc, meta, err := getDocByRef(ctx, api, peer, targetMsgID)
		if err != nil {
			return fail("ERR_DOWNLOAD", err)
		}
		encrypted := isEncryptedMeta(meta)
		if encrypted && !ageDecryptAvailable() {
			return fail("ERR_DECRYPT", errors.New("object is encrypted; set MTPROTO_STORE_AGE_PASSPHRASE or MTPROTO_STORE_AGE_IDENTITY"))
		}

		// writePayload runs produce, which writes the stored (ciphertext, when
		// encrypted) bytes to the writer it is given; for an encrypted object it is
		// piped through age into stdout, otherwise it writes stdout directly. The
		// producer's own error (verify/download) is preferred over the decrypt-side
		// error so the right code reaches stderr.
		writePayload := func(produce func(w io.Writer) error) error {
			if !encrypted {
				return produce(os.Stdout)
			}
			ids, idErr := ageIdentities()
			if idErr != nil {
				return fail("ERR_DECRYPT", idErr)
			}
			pr, pw := io.Pipe()
			var produceErr error
			done := make(chan struct{})
			go func() {
				produceErr = produce(pw)
				_ = pw.CloseWithError(produceErr)
				close(done)
			}()
			r, dErr := age.Decrypt(pr, ids...)
			if dErr != nil {
				_ = pr.CloseWithError(dErr)
				<-done
				if produceErr != nil {
					return produceErr
				}
				return fail("ERR_DECRYPT", dErr)
			}
			_, cErr := io.Copy(os.Stdout, r)
			if cErr != nil {
				// Unblock the producer (stuck in pw.Write once age stopped draining)
				// so <-done cannot hang forever on a non-SIGPIPE stdout write error.
				_ = pr.CloseWithError(cErr)
			}
			<-done
			if produceErr != nil {
				return produceErr
			}
			if cErr != nil {
				return fail("ERR_DECRYPT", cErr)
			}
			return nil
		}

		if isManifestMeta(meta) {
			m, mErr := manifestFromDoc(ctx, api, doc)
			if mErr != nil {
				return fail("ERR_DOWNLOAD", mErr)
			}
			return writePayload(func(w io.Writer) error {
				if sErr := streamManifest(ctx, api, peer, m, w); sErr != nil {
					if errors.Is(sErr, errSHAMismatch) {
						return fail("ERR_VERIFY", sErr)
					}
					return fail("ERR_DOWNLOAD", sErr)
				}
				return nil
			})
		}

		// Single-file ref: stream the document out, verifying the stored sha256 as it
		// passes (over the ciphertext for an encrypted object).
		want := expectedSHA(meta)
		loc := &tg.InputDocumentFileLocation{ID: doc.ID, AccessHash: doc.AccessHash, FileReference: doc.FileReference}
		return writePayload(func(w io.Writer) error {
			h := sha256.New()
			if _, sErr := downloader.NewDownloader().WithPartSize(cfgPartSize()).Download(api, loc).Stream(ctx, io.MultiWriter(w, h)); sErr != nil {
				return fail("ERR_DOWNLOAD", sErr)
			}
			if want != "" && hex.EncodeToString(h.Sum(nil)) != want {
				return fail("ERR_VERIFY", errors.New("sha256 mismatch"))
			}
			return nil
		})
	})
	if err != nil {
		var ce *cmdErr
		if errors.As(err, &ce) {
			printErrStderr(ce.code, ce.err.Error())
		} else {
			printErrStderr("ERR_CLIENT", err.Error())
		}
	}
}

// cmdVerify streams a stored document straight into a hasher and compares the
// result with the sha256 recorded in its caption, without writing the (possibly
// huge) file to disk. Detects corruption or tampering of a stored object.
func cmdVerify(destID, ref string) {
	dest, _ := loadDestConfig()
	msgID, err := strconv.Atoi(ref)
	if err != nil || msgID <= 0 {
		printError("ERR_INVALID_REF", "Reference must be a positive message ID")
		return
	}
	if err := validateTransferConfig(); err != nil {
		printError("ERR_INVALID_ARGS", err.Error())
		return
	}
	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfgOpTimeout())
	defer cancel()
	err = client.Run(ctx, func(ctx context.Context) error {
		api := client.API()
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			printError("ERR_NOT_AUTH", "Not authenticated with Telegram")
			return nil
		}
		peer, err := parseChannelInputPeer(dest, destID, ctx, api)
		if err != nil {
			return fail("ERR_VERIFY", err)
		}
		doc, meta, err := getDocByRef(ctx, api, peer, msgID)
		if err != nil {
			return fail("ERR_VERIFY", err)
		}
		// A manifest verifies by hashing its reassembled parts, not the manifest blob.
		if isManifestMeta(meta) {
			m, err := manifestFromDoc(ctx, api, doc)
			if err != nil {
				return fail("ERR_VERIFY", err)
			}
			okv, computed, err := verifyManifest(ctx, api, peer, m)
			if err != nil {
				return fail("ERR_VERIFY", err)
			}
			printJSON(map[string]any{
				"ok":       true,
				"verified": okv,
				"sha256":   computed,
				"expected": m.SHA256,
				"size":     m.Size,
				"parts":    m.PartCount,
			})
			return nil
		}
		want := expectedSHA(meta)
		if want == "" {
			printJSON(map[string]any{
				"ok":       true,
				"verified": false,
				"size":     doc.Size,
				"message":  "no stored sha256 to verify against",
			})
			return nil
		}
		h := sha256.New()
		loc := &tg.InputDocumentFileLocation{
			ID:            doc.ID,
			AccessHash:    doc.AccessHash,
			FileReference: doc.FileReference,
		}
		if _, err := downloader.NewDownloader().WithPartSize(cfgPartSize()).Download(api, loc).Stream(ctx, h); err != nil {
			return fail("ERR_VERIFY", fmt.Errorf("stream failed: %w", err))
		}
		got := hex.EncodeToString(h.Sum(nil))
		printJSON(map[string]any{
			"ok":       true,
			"verified": got == want,
			"sha256":   got,
			"expected": want,
			"size":     doc.Size,
		})
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

func parseVerifyArgs(args []string) (dest, ref, unknown string) {
	dest = "telegram"
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--dest" || a == "-dest" {
			if i+1 < len(args) {
				dest = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--dest=") || strings.HasPrefix(a, "-dest=") {
			dest = strings.SplitN(a, "=", 2)[1]
		} else if a == "--ref" || a == "-ref" {
			if i+1 < len(args) {
				ref = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--ref=") || strings.HasPrefix(a, "-ref=") {
			ref = strings.SplitN(a, "=", 2)[1]
		} else if strings.HasPrefix(a, "-") {
			if unknown == "" {
				unknown = a
			}
		} else if ref == "" {
			ref = a
		}
	}
	return
}

// cmdMeta returns the stored metadata for one object by ref, without downloading
// the payload: a cheap inspection of a single item.
func cmdMeta(destID, ref string) {
	dest, _ := loadDestConfig()
	msgID, err := strconv.Atoi(ref)
	if err != nil || msgID <= 0 {
		printError("ERR_INVALID_REF", "Reference must be a positive message ID")
		return
	}
	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	err = client.Run(ctx, func(ctx context.Context) error {
		api := client.API()
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			printError("ERR_NOT_AUTH", "Not authenticated with Telegram")
			return nil
		}
		peer, err := parseChannelInputPeer(dest, destID, ctx, api)
		if err != nil {
			return fail("ERR_META", err)
		}
		doc, meta, err := getDocByRef(ctx, api, peer, msgID)
		if err != nil {
			return fail("ERR_META", err)
		}
		entry := map[string]any{
			"ok":         true,
			"message_id": msgID,
			"name":       docFileName(doc),
			"size":       doc.Size,
			"meta":       meta,
		}
		// For a manifest, surface the logical object (original name/total size).
		if isManifestMeta(meta) {
			if n, ok := meta["name"].(string); ok {
				entry["name"] = n
			}
			if s, ok := meta["size"].(float64); ok {
				entry["size"] = int64(s)
			}
			if pc, ok := meta["part_count"].(float64); ok {
				entry["parts"] = int(pc)
			}
		}
		printJSON(entry)
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

// cmdUsage reports how many objects and how many bytes the storage channel holds.
func cmdUsage(destID string) {
	dest, _ := loadDestConfig()
	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfgOpTimeout())
	defer cancel()
	err = client.Run(ctx, func(ctx context.Context) error {
		api := client.API()
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			printError("ERR_NOT_AUTH", "Not authenticated with Telegram")
			return nil
		}
		peer, err := parseChannelInputPeer(dest, destID, ctx, api)
		if err != nil {
			return fail("ERR_LIST", err)
		}
		objects := 0
		var bytesTotal int64
		if err := eachStoredDoc(ctx, api, peer, func(msgID, date int, doc *tg.Document, meta map[string]any) {
			if isPartMeta(meta) {
				return // counted via its manifest's total size, not twice
			}
			objects++
			if isManifestMeta(meta) {
				if s, ok := meta["size"].(float64); ok {
					bytesTotal += int64(s)
					return
				}
			}
			bytesTotal += doc.Size
		}); err != nil {
			return fail("ERR_LIST", err)
		}
		printJSON(map[string]any{
			"ok":      true,
			"objects": objects,
			"bytes":   bytesTotal,
		})
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

func cmdLogout() {
	client, err := createClient()
	if err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		_ = client.Run(ctx, func(ctx context.Context) error {
			_, _ = client.API().AuthLogOut(ctx)
			return nil
		})
		cancel()
	}

	_ = os.Remove(getSessionPath())
	_ = os.Remove(getStagingPath())
	_ = os.Remove(getDestPath())

	printJSON(map[string]any{
		"ok": true,
	})
}

func parseUploadArgs(args []string) (dest, dir, opid, name string, stdin bool, unknown string) {
	dest = "telegram"
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--stdin" || a == "-stdin" {
			stdin = true
		} else if a == "--dest" || a == "-dest" {
			if i+1 < len(args) {
				dest = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--dest=") || strings.HasPrefix(a, "-dest=") {
			dest = strings.SplitN(a, "=", 2)[1]
		} else if a == "--dir" || a == "-dir" {
			if i+1 < len(args) {
				dir = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--dir=") || strings.HasPrefix(a, "-dir=") {
			dir = strings.SplitN(a, "=", 2)[1]
		} else if a == "--name" || a == "-name" {
			if i+1 < len(args) {
				name = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--name=") || strings.HasPrefix(a, "-name=") {
			name = strings.SplitN(a, "=", 2)[1]
		} else if a == "--opid" || a == "-opid" {
			if i+1 < len(args) {
				opid = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--opid=") || strings.HasPrefix(a, "-opid=") {
			opid = strings.SplitN(a, "=", 2)[1]
		} else if strings.HasPrefix(a, "-") {
			if unknown == "" {
				unknown = a
			}
		} else {
			if dest == "telegram" {
				dest = a
			} else if dir == "" {
				dir = a
			} else if opid == "" {
				opid = a
			}
		}
	}
	return
}

func parseDownloadArgs(args []string) (dest, ref, out, opid string, stdout bool, unknown string) {
	dest = "telegram"
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--stdout" || a == "-stdout" {
			stdout = true
		} else if a == "--dest" || a == "-dest" {
			if i+1 < len(args) {
				dest = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--dest=") || strings.HasPrefix(a, "-dest=") {
			dest = strings.SplitN(a, "=", 2)[1]
		} else if a == "--ref" || a == "-ref" {
			if i+1 < len(args) {
				ref = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--ref=") || strings.HasPrefix(a, "-ref=") {
			ref = strings.SplitN(a, "=", 2)[1]
		} else if a == "--out" || a == "-out" {
			if i+1 < len(args) {
				out = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--out=") || strings.HasPrefix(a, "-out=") {
			out = strings.SplitN(a, "=", 2)[1]
		} else if a == "--opid" || a == "-opid" {
			if i+1 < len(args) {
				opid = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--opid=") || strings.HasPrefix(a, "-opid=") {
			opid = strings.SplitN(a, "=", 2)[1]
		} else if strings.HasPrefix(a, "-") {
			if unknown == "" {
				unknown = a
			}
		} else {
			if dest == "telegram" {
				dest = a
			} else if ref == "" {
				ref = a
			} else if out == "" {
				out = a
			} else if opid == "" {
				opid = a
			}
		}
	}
	return
}

func parseListRemoteArgs(args []string) (dest, unknown string) {
	dest = "telegram"
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--dest" || a == "-dest" {
			if i+1 < len(args) {
				dest = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--dest=") || strings.HasPrefix(a, "-dest=") {
			dest = strings.SplitN(a, "=", 2)[1]
		} else if strings.HasPrefix(a, "-") {
			if unknown == "" {
				unknown = a
			}
		} else {
			dest = a
		}
	}
	return
}

func dedupInts(in []int) []int {
	seen := make(map[int]bool, len(in))
	out := make([]int, 0, len(in))
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func cmdDelete(destID string, refs []int) {
	if len(refs) == 0 {
		printError("ERR_INVALID_REF", "at least one --ref <message_id> is required")
		return
	}
	dest, _ := loadDestConfig()
	client, err := createClient()
	if err != nil {
		printError("ERR_CLIENT", err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	err = client.Run(ctx, func(ctx context.Context) error {
		api := client.API()
		status, err := client.Auth().Status(ctx)
		if err != nil || status == nil || !status.Authorized {
			printError("ERR_NOT_AUTH", "Not authenticated with Telegram")
			return nil
		}
		peer, err := parseChannelInputPeer(dest, destID, ctx, api)
		if err != nil {
			return fail("ERR_DELETE", err)
		}
		inputChannel, ok := peer.(*tg.InputPeerChannel)
		if !ok {
			return fail("ERR_DELETE", errors.New("invalid channel peer"))
		}
		// Expand any manifest ref into its part ids so deleting an object removes its
		// parts too, not just the manifest (best-effort; a ref we cannot inspect is
		// still deleted directly).
		toDelete := append([]int(nil), refs...)
		for _, r := range refs {
			if doc, meta, err := getDocByRef(ctx, api, peer, r); err == nil && isManifestMeta(meta) {
				if m, err := manifestFromDoc(ctx, api, doc); err == nil {
					for _, p := range m.Parts {
						toDelete = append(toDelete, p.MessageID)
					}
				}
			}
		}
		toDelete = dedupInts(toDelete)

		affected, err := api.ChannelsDeleteMessages(ctx, &tg.ChannelsDeleteMessagesRequest{
			Channel: &tg.InputChannel{
				ChannelID:  inputChannel.ChannelID,
				AccessHash: inputChannel.AccessHash,
			},
			ID: toDelete,
		})
		if err != nil {
			return fail("ERR_DELETE", err)
		}
		affectedCount := 0
		if affected != nil {
			affectedCount = affected.PtsCount
		}
		// `deleted` echoes the requested ids; `affected` is how many the server
		// actually removed (ids that did not exist do not count), so a caller can
		// tell a full delete from a partial one.
		printJSON(map[string]any{
			"ok":       true,
			"deleted":  refs,
			"affected": affectedCount,
		})
		return nil
	})
	if err != nil {
		emitRunError(err)
	}
}

func parseDeleteArgs(args []string) (dest string, refs []int, unknown, badRef string) {
	dest = "telegram"
	var refStr string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--dest" || a == "-dest" {
			if i+1 < len(args) {
				dest = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--dest=") || strings.HasPrefix(a, "-dest=") {
			dest = strings.SplitN(a, "=", 2)[1]
		} else if a == "--ref" || a == "-ref" {
			if i+1 < len(args) {
				refStr = args[i+1]
				i++
			}
		} else if strings.HasPrefix(a, "--ref=") || strings.HasPrefix(a, "-ref=") {
			refStr = strings.SplitN(a, "=", 2)[1]
		} else if strings.HasPrefix(a, "-") {
			if unknown == "" {
				unknown = a
			}
		} else {
			refStr = a
		}
	}
	for _, p := range strings.Split(refStr, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if id, err := strconv.Atoi(p); err == nil && id > 0 {
			refs = append(refs, id)
		} else if badRef == "" {
			badRef = p
		}
	}
	return
}

func main() {
	run()
	if exitFailed {
		os.Exit(1)
	}
}

func run() {
	if len(os.Args) < 2 {
		printError("ERR_NO_COMMAND", "Subcommand required (send-code, sign-in, bot-login, check-auth, init-storage, upload, download, verify, meta, list-remote, usage, delete, logout)")
		os.Exit(1)
	}

	verb := os.Args[1]
	args := os.Args[2:]

	// Accept the conventional flag spellings of the version query as the `version` verb.
	if verb == "--version" || verb == "-version" || verb == "-v" {
		verb = "version"
	}

	switch verb {
	case "send-code":
		fs := flag.NewFlagSet("send-code", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		phone := fs.String("phone", "", "Phone number")
		if err := fs.Parse(args); err != nil {
			printError("ERR_INVALID_ARGS", err.Error())
			return
		}
		cmdSendCode(*phone)

	case "sign-in":
		fs := flag.NewFlagSet("sign-in", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		phone := fs.String("phone", "", "Phone number")
		code := fs.String("code", "", "Login code")
		password := fs.String("password", "", "2FA password")
		if err := fs.Parse(args); err != nil {
			printError("ERR_INVALID_ARGS", err.Error())
			return
		}
		cmdSignIn(*phone, *code, *password)

	case "check-auth", "status":
		cmdCheckAuth()

	case "init-storage":
		fs := flag.NewFlagSet("init-storage", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		title := fs.String("title", "", "Channel title")
		channelID := fs.String("channel-id", "", "Pin a specific channel by its id (overrides discovery)")
		if err := fs.Parse(args); err != nil {
			printError("ERR_INVALID_ARGS", err.Error())
			return
		}
		cmdInitStorage(*title, *channelID)

	case "upload":
		dest, dir, opid, name, stdin, bad := parseUploadArgs(args)
		if bad != "" {
			printError("ERR_INVALID_ARGS", "unknown flag: "+bad)
			return
		}
		if stdin {
			if dir != "" {
				printError("ERR_INVALID_ARGS", "--stdin and --dir are mutually exclusive")
				return
			}
			cmdUploadStream(dest, name, opid)
		} else {
			cmdUpload(dest, dir, opid)
		}

	case "list-remote", "list-backups":
		dest, bad := parseListRemoteArgs(args)
		if bad != "" {
			printError("ERR_INVALID_ARGS", "unknown flag: "+bad)
			return
		}
		cmdListBackups(dest)

	case "download":
		dest, ref, out, opid, stdout, bad := parseDownloadArgs(args)
		if bad != "" {
			printError("ERR_INVALID_ARGS", "unknown flag: "+bad)
			return
		}
		if stdout {
			if out != "" {
				printErrStderr("ERR_INVALID_ARGS", "--stdout and --out are mutually exclusive")
				return
			}
			cmdDownloadStream(dest, ref, opid)
		} else {
			cmdDownload(dest, ref, out, opid)
		}

	case "verify":
		dest, ref, bad := parseVerifyArgs(args)
		if bad != "" {
			printError("ERR_INVALID_ARGS", "unknown flag: "+bad)
			return
		}
		cmdVerify(dest, ref)

	case "meta":
		dest, ref, bad := parseVerifyArgs(args)
		if bad != "" {
			printError("ERR_INVALID_ARGS", "unknown flag: "+bad)
			return
		}
		cmdMeta(dest, ref)

	case "usage":
		dest, bad := parseListRemoteArgs(args)
		if bad != "" {
			printError("ERR_INVALID_ARGS", "unknown flag: "+bad)
			return
		}
		cmdUsage(dest)

	case "delete":
		dest, refs, bad, badRef := parseDeleteArgs(args)
		if bad != "" {
			printError("ERR_INVALID_ARGS", "unknown flag: "+bad)
			return
		}
		if badRef != "" {
			printError("ERR_INVALID_REF", "invalid message id: "+badRef)
			return
		}
		cmdDelete(dest, refs)

	case "bot-login":
		fs := flag.NewFlagSet("bot-login", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		token := fs.String("token", "", "Bot token")
		if err := fs.Parse(args); err != nil {
			printError("ERR_INVALID_ARGS", err.Error())
			return
		}
		cmdBotLogin(*token)

	case "logout":
		cmdLogout()

	case "version":
		printJSON(map[string]any{
			"ok":      true,
			"version": version,
			"commit":  commit,
		})

	default:
		printError("ERR_UNKNOWN_VERB", fmt.Sprintf("Unknown subcommand '%s'", verb))
		os.Exit(1)
	}
}
