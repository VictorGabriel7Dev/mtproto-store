package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/dcs"
	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"github.com/gotd/td/tgtest"
	"github.com/gotd/td/tgtest/cluster"
)

// fakeTelegram is an in-memory server for whole commands. calls records the requests by
// name, and a handler returns the answer or an error for each.
type fakeTelegram struct {
	t     *testing.T
	d     *tgtest.Dispatcher
	mu    sync.Mutex
	calls []string

	// The channel, once withChannel is on.
	messages map[int]*tg.Message
	bodies   map[int64][]byte // by document id
	chunks   map[int64][]byte // uploads in progress, by file id
	deleted  []int
	silentOn string // a document whose name ends like this is stored without an answer
}

// withChannel makes the server keep one channel: uploads, messages, history, downloads and
// deletions, enough for whole objects to go in and come out.
func (f *fakeTelegram) withChannel() *fakeTelegram {
	f.messages, f.bodies, f.chunks = map[int]*tg.Message{}, map[int64][]byte{}, map[int64][]byte{}
	saveTestChannel(f.t, 5, "x_MTPS")
	list := func(keep func(id int) bool) *tg.MessagesMessages {
		res := &tg.MessagesMessages{}
		ids := slices.Sorted(maps.Keys(f.messages))
		slices.Reverse(ids)
		for _, id := range ids {
			if keep(id) {
				res.Messages = append(res.Messages, f.messages[id])
			}
		}
		return res
	}
	put := func(file int64, part int, b []byte) {
		if need := part*cfgPartSize() + len(b); len(f.chunks[file]) < need {
			f.chunks[file] = append(f.chunks[file], make([]byte, need-len(f.chunks[file]))...)
		}
		copy(f.chunks[file][part*cfgPartSize():], b)
	}
	f.onRequest("savePart", tg.UploadSaveFilePartRequestTypeID, func(b *bin.Buffer) (answer, error) {
		var req tg.UploadSaveFilePartRequest
		if err := req.Decode(b); err != nil {
			return nil, err
		}
		put(req.FileID, req.FilePart, req.Bytes)
		return &tg.BoolTrue{}, nil
	})
	f.onRequest("savePart", tg.UploadSaveBigFilePartRequestTypeID, func(b *bin.Buffer) (answer, error) {
		var req tg.UploadSaveBigFilePartRequest
		if err := req.Decode(b); err != nil {
			return nil, err
		}
		put(req.FileID, req.FilePart, req.Bytes)
		return &tg.BoolTrue{}, nil
	})
	f.onRequest("send", tg.MessagesSendMediaRequestTypeID, func(b *bin.Buffer) (answer, error) {
		var req tg.MessagesSendMediaRequest
		if err := req.Decode(b); err != nil {
			return nil, err
		}
		media := req.Media.(*tg.InputMediaUploadedDocument)
		name := media.Attributes[0].(*tg.DocumentAttributeFilename).FileName
		var file int64
		switch in := media.File.(type) {
		case *tg.InputFile:
			file = in.ID
		case *tg.InputFileBig:
			file = in.ID
		}
		msg := f.post(req.Message, f.chunks[file])
		if f.silentOn != "" && strings.HasSuffix(name, f.silentOn) {
			return nil, nil
		}
		return &tg.Updates{Updates: []tg.UpdateClass{&tg.UpdateNewChannelMessage{Message: msg}}}, nil
	})
	f.onRequest("getMessages", tg.ChannelsGetMessagesRequestTypeID, func(b *bin.Buffer) (answer, error) {
		var req tg.ChannelsGetMessagesRequest
		if err := req.Decode(b); err != nil {
			return nil, err
		}
		return list(func(id int) bool {
			return slices.ContainsFunc(req.ID, func(m tg.InputMessageClass) bool { return m.(*tg.InputMessageID).ID == id })
		}), nil
	})
	f.onRequest("history", tg.MessagesGetHistoryRequestTypeID, func(b *bin.Buffer) (answer, error) {
		var req tg.MessagesGetHistoryRequest
		if err := req.Decode(b); err != nil {
			return nil, err
		}
		return list(func(id int) bool { return id > req.MinID && (req.OffsetID == 0 || id < req.OffsetID) }), nil
	})
	f.onRequest("getFile", tg.UploadGetFileRequestTypeID, func(b *bin.Buffer) (answer, error) {
		var req tg.UploadGetFileRequest
		if err := req.Decode(b); err != nil {
			return nil, err
		}
		body := f.bodies[req.Location.(*tg.InputDocumentFileLocation).ID]
		from := min(req.Offset, int64(len(body)))
		to := min(from+int64(req.Limit), int64(len(body)))
		return &tg.UploadFile{Type: &tg.StorageFileUnknown{}, Bytes: body[from:to]}, nil
	})
	f.onRequest("delete", tg.ChannelsDeleteMessagesRequestTypeID, func(b *bin.Buffer) (answer, error) {
		var req tg.ChannelsDeleteMessagesRequest
		if err := req.Decode(b); err != nil {
			return nil, err
		}
		n := 0
		for _, id := range req.ID {
			if f.messages[id] != nil {
				n++
				f.deleted = append(f.deleted, id)
				delete(f.messages, id)
			}
		}
		return &tg.MessagesAffectedMessages{PtsCount: n}, nil
	})
	return f
}

// post stores a document message with the next id.
func (f *fakeTelegram) post(caption string, body []byte) *tg.Message {
	id := 11
	for f.messages[id] != nil || slices.Contains(f.deleted, id) {
		id++
	}
	doc := &tg.Document{ID: int64(id) * 1000, Size: int64(len(body)), DCID: 2, MimeType: "application/octet-stream"}
	f.bodies[doc.ID] = body
	msg := &tg.Message{ID: id, PeerID: &tg.PeerChannel{ChannelID: 5}, Message: caption}
	msg.SetMedia(func() tg.MessageMediaClass {
		m := &tg.MessageMediaDocument{}
		m.SetDocument(doc)
		return m
	}())
	f.messages[id] = msg
	return msg
}

type answer = bin.Encoder

// newFakeTelegram starts the server, logged in, and points createClient at it.
func newFakeTelegram(t *testing.T) *fakeTelegram {
	t.Helper()
	t.Setenv("MTPROTO_STORE_STATE", t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	srv := cluster.NewCluster(cluster.Options{})
	f := &fakeTelegram{t: t, d: srv.Dispatch(2, "server")}
	f.on("getUsers", tg.UsersGetUsersRequestTypeID, func() (answer, error) {
		return &tg.UserClassVector{Elems: []tg.UserClass{&tg.User{ID: 10, Self: true, FirstName: "T"}}}, nil
	})
	go func() { _ = srv.Up(ctx) }()
	select {
	case <-srv.Ready():
	case <-time.After(60 * time.Second):
		t.Fatal("test server did not start")
	}
	if err := os.MkdirAll(getStateDir()+"/creds", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(getSessionPath(), []byte("x"), 0600); err != nil { // "there is a session"
		t.Fatal(err)
	}
	store := &session.StorageMemory{}
	adjustClient = func(o *telegram.Options) {
		o.PublicKeys, o.Resolver, o.DCList, o.SessionStorage = srv.Keys(), srv.Resolver(), srv.List(), store
	}
	t.Cleanup(func() { adjustClient = nil; cancel() })
	return f
}

func (f *fakeTelegram) on(name string, id uint32, h func() (answer, error)) {
	f.onRequest(name, id, func(*bin.Buffer) (answer, error) { return h() })
}

// onRequest also hands the encoded request over. A nil answer with a nil error means that
// the server stays silent.
func (f *fakeTelegram) onRequest(name string, id uint32, h func(b *bin.Buffer) (answer, error)) {
	f.d.HandleFunc(id, func(s *tgtest.Server, r *tgtest.Request) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.calls = append(f.calls, name)
		res, err := h(r.Buf)
		if res == nil && err == nil {
			return nil
		}
		if err != nil {
			rpc, _ := tgerr.As(err)
			return s.SendErr(r, rpc)
		}
		return s.SendResult(r, res)
	})
}

func (f *fakeTelegram) called(name string) bool {
	for _, c := range f.calls {
		if c == name {
			return true
		}
	}
	return false
}

// runCommand executes a command line and returns its JSON object and whether it failed.
func runCommand(t *testing.T, args ...string) (map[string]any, bool) {
	t.Helper()
	stdoutClaimed, exitFailed = false, false
	oldArgs, oldOut := os.Args, os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Args, os.Stdout = append([]string{"mtproto-store"}, args...), w
	run()
	_ = w.Close()
	os.Args, os.Stdout = oldArgs, oldOut
	out, _ := io.ReadAll(r)
	var res map[string]any
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("%v: stdout is not one JSON object: %q", args, out)
	}
	return res, exitFailed
}

func wantCode(t *testing.T, code string, args ...string) {
	t.Helper()
	res, failed := runCommand(t, args...)
	if res["ok"] != false || !failed || res["code"] != code {
		t.Fatalf("%v: got %v (failed=%v), want %s", args, res, failed, code)
	}
}

func saveTestChannel(t *testing.T, id int64, title string) {
	t.Helper()
	if err := saveDestConfig(&tg.Channel{ID: id, AccessHash: 1, Title: title}, nil); err != nil {
		t.Fatal(err)
	}
}

func channel(id int64, title string) *tg.Channel {
	ch := &tg.Channel{ID: id, Title: title, Photo: &tg.ChatPhotoEmpty{}}
	ch.SetAccessHash(1)
	return ch
}

var errFlaky = tgerr.New(400, "SOMETHING_FAILED")

// TestLoginCheckFailureIsNotLoggedOut: failing to ask is not the same as being logged out.
func TestLoginCheckFailureIsNotLoggedOut(t *testing.T) {
	f := newFakeTelegram(t)
	saveTestChannel(t, 5, "x_MTPS")
	f.on("getUsers", tg.UsersGetUsersRequestTypeID, func() (answer, error) { return nil, errFlaky })
	wantCode(t, "ERR_CLIENT", "list-remote")
	wantCode(t, "ERR_CLIENT", "check-auth")
	f.on("getUsers", tg.UsersGetUsersRequestTypeID, func() (answer, error) {
		return nil, tgerr.New(401, "AUTH_KEY_UNREGISTERED")
	})
	wantCode(t, "ERR_NOT_AUTH", "list-remote")
}

// TestDeleteKeepsManifestItCannotRead: a failed lookup must not delete the manifest and
// orphan its parts, while a message that is simply gone does not block the rest.
func TestDeleteKeepsManifestItCannotRead(t *testing.T) {
	f := newFakeTelegram(t)
	saveTestChannel(t, 5, "x_MTPS")
	f.on("delete", tg.ChannelsDeleteMessagesRequestTypeID, func() (answer, error) {
		return &tg.MessagesAffectedMessages{PtsCount: 1}, nil
	})
	f.on("getMessages", tg.ChannelsGetMessagesRequestTypeID, func() (answer, error) { return nil, errFlaky })
	wantCode(t, "ERR_DELETE", "delete", "--ref", "7")
	if f.called("delete") {
		t.Fatal("deleted a message it could not read")
	}
	f.on("getMessages", tg.ChannelsGetMessagesRequestTypeID, func() (answer, error) {
		return &tg.MessagesMessages{Messages: []tg.MessageClass{&tg.MessageEmpty{ID: 7}}}, nil
	})
	if res, failed := runCommand(t, "delete", "--ref", "7"); failed {
		t.Fatalf("got %v", res)
	}
}

// TestInitStorageNeverDuplicates: a channel is created only when it is known that there
// is none.
func TestInitStorageNeverDuplicates(t *testing.T) {
	f := newFakeTelegram(t)
	saveTestChannel(t, 5, "renamed")
	f.on("create", tg.ChannelsCreateChannelRequestTypeID, func() (answer, error) {
		return &tg.Updates{Chats: []tg.ChatClass{channel(9, "new_MTPS")}}, nil
	})
	f.on("getChannels", tg.ChannelsGetChannelsRequestTypeID, func() (answer, error) { return nil, errFlaky })
	wantCode(t, "ERR_INIT_STORAGE", "init-storage")
	if f.called("create") {
		t.Fatal("created a second channel after a failed lookup")
	}
	f.on("getChannels", tg.ChannelsGetChannelsRequestTypeID, func() (answer, error) {
		return nil, tgerr.New(400, "CHANNEL_INVALID")
	})
	f.on("getDialogs", tg.MessagesGetDialogsRequestTypeID, func() (answer, error) { return &tg.MessagesDialogs{}, nil })
	if res, failed := runCommand(t, "init-storage"); failed || res["created"] != true {
		t.Fatalf("got %v", res)
	}
}

// TestCheckAuthKeepsPinnedChannel: reporting the state must not replace the channel that
// was pinned by id, whose title does not carry the tag.
func TestCheckAuthKeepsPinnedChannel(t *testing.T) {
	f := newFakeTelegram(t)
	saveTestChannel(t, 5, "pinned by id")
	f.on("getChannels", tg.ChannelsGetChannelsRequestTypeID, func() (answer, error) {
		return &tg.MessagesChats{Chats: []tg.ChatClass{channel(5, "pinned by id")}}, nil
	})
	f.on("getDialogs", tg.MessagesGetDialogsRequestTypeID, func() (answer, error) {
		return &tg.MessagesDialogs{
			Dialogs:  []tg.DialogClass{&tg.Dialog{Peer: &tg.PeerChannel{ChannelID: 6}, TopMessage: 1}},
			Messages: []tg.MessageClass{&tg.Message{ID: 1, PeerID: &tg.PeerChannel{ChannelID: 6}}},
			Chats:    []tg.ChatClass{channel(6, "other_MTPS")},
		}, nil
	})
	res, failed := runCommand(t, "check-auth")
	if ch, _ := res["channel"].(map[string]any); failed || ch["id"] != "-1005" {
		t.Fatalf("got %v", res)
	}
	if dest, _ := loadDestConfig(); dest == nil || dest.ChannelRawID != 5 {
		t.Fatalf("saved channel replaced: %+v", dest)
	}
}

// TestLogoutTellsWhetherItRevoked: the local session goes either way, but the caller
// learns whether the server ended it.
func TestLogoutTellsWhetherItRevoked(t *testing.T) {
	f := newFakeTelegram(t)
	session := func() {
		if err := os.MkdirAll(getStateDir()+"/creds", 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(getSessionPath(), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	session()
	wantCode(t, "ERR_INVALID_ARGS", "logout", "--help")
	if _, err := os.Stat(getSessionPath()); err != nil {
		t.Fatal("a help request logged out")
	}
	f.on("logOut", tg.AuthLogOutRequestTypeID, func() (answer, error) { return nil, errFlaky })
	if res, _ := runCommand(t, "logout"); res["ok"] != true || res["revoked"] != false {
		t.Fatalf("got %v", res)
	}
	session()
	leftover := getSessionPath() + ".123.tmp"
	if err := os.WriteFile(leftover, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	f.on("logOut", tg.AuthLogOutRequestTypeID, func() (answer, error) { return &tg.AuthLoggedOut{}, nil })
	if res, _ := runCommand(t, "logout"); res["revoked"] != true {
		t.Fatalf("got %v", res)
	}
	if _, err := os.Stat(getSessionPath()); err == nil {
		t.Fatal("local session left behind")
	}
	if _, err := os.Stat(leftover); err == nil {
		t.Fatal("a copy of the session was left behind")
	}
}

// TestUnreachableServer: with nobody answering, a command gives up at its own deadline,
// without the grace that only a cleanup needs.
func TestUnreachableServer(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	t.Setenv("MTPROTO_STORE_STATE", t.TempDir())
	t.Setenv("MTPROTO_STORE_TIMEOUT_SEC", "2")
	adjustClient = func(o *telegram.Options) {
		o.DCList = dcs.List{Options: []tg.DCOption{{ID: 2, IPAddress: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port}}}
		o.Resolver = dcs.Plain(dcs.PlainOptions{})
	}
	defer func() { adjustClient = nil }()
	start := time.Now()
	wantCode(t, "ERR_CLIENT", "usage")
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("took %s with a 2 s timeout", took)
	}
}

// TestArguments: mistakes are caught before any connection.
func TestArguments(t *testing.T) {
	t.Setenv("MTPROTO_STORE_STATE", t.TempDir())
	wantCode(t, "ERR_INVALID_ARGS", "upload", "--dir", ".", "--opid", "../../x")
	wantCode(t, "ERR_INVALID_ARGS", "download", "--ref", "1", "--out", "x", "--opid", "a/b")
	wantCode(t, "ERR_INVALID_ARGS", "download", "--ref", "1", "--out", t.TempDir())
	wantCode(t, "ERR_INVALID_ARGS", "delete", "--ref", "5,", "7")
	t.Setenv("MTPROTO_STORE_PART_KB", "64")
	if err := validateTransferConfig(); err != nil {
		t.Fatalf("a small part size alone must work: %v", err)
	}
	t.Setenv("MTPROTO_STORE_CHUNK_MB", "1900")
	if err := validateTransferConfig(); err == nil || !strings.Contains(err.Error(), "max 3999") {
		t.Fatalf("got %v", err)
	}
}

// withStdin feeds b to the command as its standard input.
func withStdin(t *testing.T, b []byte) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = f
	t.Cleanup(func() { os.Stdin = old; _ = f.Close() })
}

func payload(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i * 7 / 5)
	}
	return b
}

// TestObjectsRoundTrip stores and restores a split object and a directory, plain and
// encrypted, through the commands themselves.
func TestObjectsRoundTrip(t *testing.T) {
	for _, pass := range []string{"", "secret"} {
		t.Run("passphrase="+pass, func(t *testing.T) {
			f := newFakeTelegram(t).withChannel()
			t.Setenv("MTPROTO_STORE_CHUNK_MB", "1")
			t.Setenv("MTPROTO_STORE_AGE_PASSPHRASE", pass)
			want := payload(2<<20 + 12345)
			withStdin(t, want)
			res, failed := runCommand(t, "upload", "--stdin", "--name", "a.tar")
			if failed || res["parts"] != float64(3) {
				t.Fatalf("upload: %v", res)
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "small"), want[:1000], 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "large"), want, 0600); err != nil {
				t.Fatal(err)
			}
			batch, failed := runCommand(t, "upload", "--dir", dir)
			if failed {
				t.Fatalf("upload --dir: %v", batch)
			}
			refs := map[string][]byte{ref(res): want}
			for _, u := range batch["uploaded"].([]any) {
				e := u.(map[string]any)
				refs[ref(e)] = map[string][]byte{"small": want[:1000], "large": want}[e["name"].(string)]
			}
			for id, body := range refs {
				out := filepath.Join(t.TempDir(), "out")
				if res, failed := runCommand(t, "download", "--ref", id, "--out", out); failed || res["verified"] != true {
					t.Fatalf("download %s: %v", id, res)
				}
				if got, _ := os.ReadFile(out); !bytes.Equal(got, body) {
					t.Fatalf("object %s came back different", id)
				}
				if res, _ := runCommand(t, "verify", "--ref", id); res["verified"] != true {
					t.Fatalf("verify %s: %v", id, res)
				}
				if res, failed := runCommand(t, "delete", "--ref", id); failed {
					t.Fatalf("delete %s: %v", id, res)
				}
			}
			if len(f.messages) != 0 {
				t.Fatalf("%d messages left after deleting everything", len(f.messages))
			}
		})
	}
}

func ref(e map[string]any) string {
	b, _ := json.Marshal(e["message_id"])
	return string(b)
}

// TestLostManifestIsRemoved: the server stores the manifest but the answer never comes.
// The failed upload must not leave an object that looks complete.
func TestLostManifestIsRemoved(t *testing.T) {
	f := newFakeTelegram(t).withChannel()
	other := f.post(`{"marker":"`+manifestMarker+`","name":"a.tar"}`, []byte(`{"parts":[{"message_id":3}]}`))
	t.Setenv("MTPROTO_STORE_CHUNK_MB", "1")
	t.Setenv("MTPROTO_STORE_TIMEOUT_SEC", "12")
	f.silentOn = ".manifest.json"
	withStdin(t, payload(1<<20+5))
	wantCode(t, "ERR_UPLOAD", "upload", "--stdin", "--name", "a.tar")
	if len(f.messages) != 1 || f.messages[other.ID] == nil {
		t.Fatalf("left behind: %v", slices.Sorted(maps.Keys(f.messages)))
	}
}

// TestDeleteOnlyRemovesParts: a manifest that names other messages cannot take them along.
func TestDeleteOnlyRemovesParts(t *testing.T) {
	f := newFakeTelegram(t).withChannel()
	victim := f.post(`{"name":"someone else's"}`, []byte("x"))
	part := f.post(`{"part":true}`, []byte("y"))
	body, _ := json.Marshal(fileManifest{Marker: manifestMarker, Parts: []manifestPart{{MessageID: victim.ID}, {MessageID: part.ID}}})
	forged := f.post(`{"marker":"`+manifestMarker+`"}`, body)
	id, _ := json.Marshal(forged.ID)
	if res, failed := runCommand(t, "delete", "--ref", string(id)); failed || res["affected"] != float64(2) {
		t.Fatalf("got %v", res)
	}
	if len(f.messages) != 1 || f.messages[victim.ID] == nil {
		t.Fatalf("deleted %v", f.deleted)
	}
}

// TestExplicitDestination: a channel named by id is used or refused, never replaced by the
// saved one.
func TestExplicitDestination(t *testing.T) {
	f := newFakeTelegram(t).withChannel()
	msg := f.post(`{"name":"a"}`, []byte("x"))
	f.on("getDialogs", tg.MessagesGetDialogsRequestTypeID, func() (answer, error) { return &tg.MessagesDialogs{}, nil })
	id, _ := json.Marshal(msg.ID)
	wantCode(t, "ERR_DELETE", "delete", "--dest", "-1009", "--ref", string(id))
	if len(f.deleted) != 0 {
		t.Fatal("deleted from the saved channel")
	}
	if res, failed := runCommand(t, "delete", "--dest", "-1005", "--ref", string(id)); failed {
		t.Fatalf("got %v", res)
	}
}

// TestDirectoryEntries: what is not a file is reported, not uploaded and not waited for.
func TestDirectoryEntries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no FIFOs")
	}
	newFakeTelegram(t).withChannel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "file"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/nowhere", filepath.Join(dir, "dangling")); err != nil {
		t.Fatal(err)
	}
	if err := makeFIFO(filepath.Join(dir, "pipe")); err != nil {
		t.Skip(err)
	}
	res, failed := runCommand(t, "upload", "--dir", dir)
	if got, _ := json.Marshal(res["skipped"]); failed || string(got) != `["dangling","pipe"]` {
		t.Fatalf("got %v", res)
	}
	if n := len(res["uploaded"].([]any)); n != 1 {
		t.Fatalf("%d uploaded", n)
	}
}

// TestRequiredEncryption: nothing goes out or comes in unencrypted, even when the key
// variable turned out empty.
func TestRequiredEncryption(t *testing.T) {
	f := newFakeTelegram(t).withChannel()
	t.Setenv("MTPROTO_STORE_REQUIRE_ENCRYPTION", "1")
	t.Setenv("MTPROTO_STORE_AGE_PASSPHRASE", "")
	withStdin(t, []byte("x"))
	wantCode(t, "ERR_ENCRYPT", "upload", "--stdin", "--name", "a")
	wantCode(t, "ERR_ENCRYPT", "upload", "--dir", t.TempDir())
	t.Setenv("MTPROTO_STORE_AGE_PASSPHRASE", "secret")
	f.post(`{"name":"planted"}`, []byte("x"))
	wantCode(t, "ERR_DECRYPT", "download", "--ref", "11", "--out", filepath.Join(t.TempDir(), "o"))
}

// TestSendCodeNeedsToKnow: a new code request ends an active session, so it is not sent
// when the session could not be checked.
func TestSendCodeNeedsToKnow(t *testing.T) {
	f := newFakeTelegram(t)
	f.on("getUsers", tg.UsersGetUsersRequestTypeID, func() (answer, error) { return nil, errFlaky })
	wantCode(t, "ERR_CLIENT", "send-code", "--phone", "5511999999999")
	if f.called("sendCode") {
		t.Fatal("code requested")
	}
}

// TestChangedFileIsRefused: what is sent must be what was hashed.
func TestChangedFileIsRefused(t *testing.T) {
	newFakeTelegram(t).withChannel()
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte("after"), 0600); err != nil {
		t.Fatal(err)
	}
	client, err := createClient()
	if err != nil {
		t.Fatal(err)
	}
	err = runClient(context.Background(), client, time.Minute, func(ctx context.Context) error {
		_, err := uploadHashed(ctx, uploader.NewUploader(client.API()), p, 5, "sha of what it was before")
		return err
	})
	if !errors.Is(err, errFileChanged) {
		t.Fatalf("got %v", err)
	}
}

// TestStalledOutput: a consumer that stops reading cannot hold the command past its deadline.
func TestStalledOutput(t *testing.T) {
	_, w := io.Pipe() // nobody reads
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := (ctxWriter{ctx, w}).Write([]byte("x")); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
}

// TestFailedPublishLeavesNoPlaintext: the decrypted temp goes away when it cannot take its
// final name, and the code says that it was the output, not the key.
func TestFailedPublishLeavesNoPlaintext(t *testing.T) {
	t.Setenv("MTPROTO_STORE_STATE", t.TempDir())
	t.Setenv("MTPROTO_STORE_AGE_PASSPHRASE", "secret")
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.WriteFile(src, []byte("plain"), 0600); err != nil {
		t.Fatal(err)
	}
	enc, _, err := encryptFileToTemp(context.Background(), src)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	if err := os.MkdirAll(filepath.Join(out, "not-empty"), 0700); err != nil {
		t.Fatal(err)
	}
	err = decryptError(context.Background(), decryptFile(context.Background(), enc, out))
	if errCode(err) != "ERR_DOWNLOAD" {
		t.Fatalf("got %v (%s)", err, errCode(err))
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "dec-*")); len(left) != 0 {
		t.Fatalf("left %v", left)
	}
}

func TestStoreChannelIsOurs(t *testing.T) {
	for _, tc := range []struct {
		ch   tg.Channel
		want bool
	}{
		{tg.Channel{Title: "a_MTPS", Creator: true}, true},
		{tg.Channel{Title: "a_MTPS"}, false},
		{tg.Channel{Title: "a_MTPS", Creator: true, Megagroup: true}, false},
		{tg.Channel{Title: "a", Creator: true}, false},
	} {
		if got := isStoreChannel(&tc.ch); got != tc.want {
			t.Errorf("%+v: got %v", tc.ch, got)
		}
	}
}

func TestParseArgs(t *testing.T) {
	for _, tc := range []struct {
		args, dest, ref, out, err string
		stdout                    bool
	}{
		{args: "--dest -1005 --ref=7 -out x", dest: "-1005", ref: "7", out: "x"},
		{args: "telegram 7 x", dest: "telegram", ref: "7", out: "x"},
		{args: "--out --ref 7", ref: "7", err: "--out needs a value"},
		{args: "--ref", err: "--ref needs a value"},
		{args: "--bogus --stdout", err: "unknown flag: --bogus", stdout: true},
		{args: "a 7 x y", dest: "a", ref: "7", out: "x", err: "unexpected argument: y"},
	} {
		var dest, ref, out string
		var stdout bool
		err := parseArgs(strings.Fields(tc.args), map[string]*string{"dest": &dest, "ref": &ref, "out": &out},
			map[string]*bool{"stdout": &stdout}, &dest, &ref, &out)
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		if dest != tc.dest || ref != tc.ref || out != tc.out || msg != tc.err || stdout != tc.stdout {
			t.Errorf("%q: got %q %q %q %v %q", tc.args, dest, ref, out, stdout, msg)
		}
	}
}

// TestSessionSurvivesConcurrentCommands: while some commands save the session, others must
// always find a whole one.
func TestSessionSurvivesConcurrentCommands(t *testing.T) {
	p := sessionFile(filepath.Join(t.TempDir(), "telegram.session"))
	want := func(b byte) []byte { return bytes.Repeat([]byte{b}, 4096) }
	ctx := context.Background()
	if err := p.StoreSession(ctx, want('a')); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var writers sync.WaitGroup
	for _, b := range []byte{'b', 'c'} {
		writers.Add(1)
		go func() {
			defer writers.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if err := p.StoreSession(ctx, want(b)); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	for range 3000 {
		got, err := p.LoadSession(ctx)
		if err != nil || len(got) != 4096 || !bytes.Equal(got, want(got[0])) {
			t.Errorf("read %d bytes, %v", len(got), err)
			break
		}
	}
	close(stop)
	writers.Wait()
	if left, _ := filepath.Glob(string(p) + ".*"); len(left) != 0 {
		t.Fatalf("left %v", left)
	}
}
