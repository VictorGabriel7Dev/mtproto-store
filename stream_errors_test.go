package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgtest"
	"github.com/gotd/td/tgtest/cluster"
)

func errCode(err error) string {
	var ce *cmdErr
	if errors.As(err, &ce) {
		return ce.code
	}
	return ""
}

func newIdentity(t *testing.T) *age.X25519Identity {
	t.Helper()
	id, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

type failingReader struct{ err error }

func (f failingReader) Read([]byte) (int, error) { return 0, f.err }

type failingWriter struct{ err error }

func (f failingWriter) Write([]byte) (int, error) { return 0, f.err }

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) { return len(p), nil }

// TestStreamCryptoRoundTrip pipes data through both stream helpers.
func TestStreamCryptoRoundTrip(t *testing.T) {
	id := newIdentity(t)
	plain := bytes.Repeat([]byte("stream"), 200_000)
	enc := encryptStream(bytes.NewReader(plain), []age.Recipient{id.Recipient()})
	var out bytes.Buffer
	err := decryptStream(func(w io.Writer) error { _, e := io.Copy(w, enc); return e }, &out, []age.Identity{id})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), plain) {
		t.Fatal("round trip differs")
	}
}

// TestEncryptStreamTagsItsOwnErrors: only a failure on the encryption side carries
// ERR_ENCRYPT, and it survives the wrapping done by the chunker.
func TestEncryptStreamTagsItsOwnErrors(t *testing.T) {
	t.Setenv("MTPROTO_STORE_STATE", t.TempDir())
	boom := errors.New("boom")
	pr := encryptStream(failingReader{boom}, []age.Recipient{newIdentity(t).Recipient()})
	_, _, _, _, err := drainChunkToTemp(pr, 1<<20, io.Discard)
	if errCode(err) != "ERR_ENCRYPT" || !errors.Is(err, boom) {
		t.Fatalf("got %v (%s)", err, errCode(err))
	}
}

// TestDecryptStreamErrorCodes: the reported code names the cause, not its echo.
func TestDecryptStreamErrorCodes(t *testing.T) {
	id := newIdentity(t)
	var ct bytes.Buffer
	w, err := age.Encrypt(&ct, id.Recipient())
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write(make([]byte, 4<<20))
	_ = w.Close()

	send := func(w io.Writer) error {
		if _, e := w.Write(ct.Bytes()); e != nil {
			return fail("ERR_DOWNLOAD", e)
		}
		return nil
	}
	tampered := func(w io.Writer) error {
		b := bytes.Clone(ct.Bytes())
		b[len(b)/2] ^= 1
		if _, e := w.Write(b); e != nil {
			return fail("ERR_DOWNLOAD", e)
		}
		return nil
	}
	broken := func(w io.Writer) error {
		_, _ = w.Write(ct.Bytes()[:1<<20])
		return fail("ERR_DOWNLOAD", errors.New("connection lost"))
	}
	cases := []struct {
		name    string
		produce func(io.Writer) error
		out     io.Writer
		id      age.Identity
		want    string
	}{
		{"wrong key", send, io.Discard, newIdentity(t), "ERR_DECRYPT"},
		{"tampered", tampered, io.Discard, id, "ERR_DECRYPT"},
		{"output fails", send, failingWriter{errors.New("disk full")}, id, "ERR_DECRYPT"},
		{"transfer fails", broken, io.Discard, id, "ERR_DOWNLOAD"},
	}
	for _, tc := range cases {
		if got := errCode(decryptStream(tc.produce, tc.out, []age.Identity{tc.id})); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

// TestStreamReadStopsAtDeadline: a producer that stays open and silent must not outlive
// the deadline.
func TestStreamReadStopsAtDeadline(t *testing.T) {
	t.Setenv("MTPROTO_STORE_STATE", t.TempDir())
	silent, _ := io.Pipe()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, _, _, err := uploadStream(ctx, nil, nil, nil, silent, "x", "", "", false, nil)
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("still blocked on the producer")
	}
}

func TestUploadDeadlineRollsBackParts(t *testing.T) {
	// Room for the connection itself on a loaded machine: the deadline covers both.
	testRollback(t, 15*time.Second, nil, context.DeadlineExceeded)
}

func TestUploadSIGTERMRollsBackParts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no SIGTERM delivery")
	}
	testRollback(t, time.Minute, func() {
		p, _ := os.FindProcess(os.Getpid())
		_ = p.Signal(syscall.SIGTERM)
	}, context.Canceled)
}

// testRollback runs a real client against an in-memory server that accepts the first
// part and never answers the second (onStall runs at that point). Once the upload is
// stopped, the posted part must still be deleted, which needs a live connection.
func testRollback(t *testing.T, timeout time.Duration, onStall func(), want error) {
	t.Setenv("MTPROTO_STORE_STATE", t.TempDir())
	t.Setenv("MTPROTO_STORE_CHUNK_MB", "1")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	srv := cluster.NewCluster(cluster.Options{})
	var sent, deleted atomic.Int32
	d := srv.Dispatch(2, "server")
	d.Result(tg.UploadSaveFilePartRequestTypeID, &tg.BoolTrue{})
	d.Result(tg.UploadSaveBigFilePartRequestTypeID, &tg.BoolTrue{})
	d.HandleFunc(tg.MessagesSendMediaRequestTypeID, func(s *tgtest.Server, r *tgtest.Request) error {
		if sent.Add(1) > 1 {
			if onStall != nil {
				onStall()
			}
			return nil
		}
		return s.SendResult(r, &tg.Updates{Updates: []tg.UpdateClass{&tg.UpdateNewChannelMessage{
			Message: &tg.Message{ID: 7, PeerID: &tg.PeerChannel{ChannelID: 1}},
		}}})
	})
	d.HandleFunc(tg.ChannelsDeleteMessagesRequestTypeID, func(s *tgtest.Server, r *tgtest.Request) error {
		deleted.Add(1)
		return s.SendResult(r, &tg.MessagesAffectedMessages{PtsCount: 1})
	})
	go func() { _ = srv.Up(ctx) }()
	select {
	case <-srv.Ready():
	case <-ctx.Done():
		t.Fatal("test server did not start")
	}

	client := telegram.NewClient(1, "hash", telegram.Options{
		PublicKeys:     srv.Keys(),
		Resolver:       srv.Resolver(),
		SessionStorage: &session.StorageMemory{},
		DCList:         srv.List(),
	})
	err := runTransfer(ctx, client, timeout, func(ctx context.Context) error {
		api := client.API()
		_, _, _, e := uploadStream(ctx, api, uploader.NewUploader(api), &tg.InputPeerChannel{ChannelID: 1, AccessHash: 1},
			io.LimitReader(zeroReader{}, 3<<20), "x", "", "", false, nil)
		return e
	})
	if !errors.Is(err, want) {
		t.Fatalf("want %v, got %v", want, err)
	}
	if sent.Load() < 2 || deleted.Load() != 1 {
		t.Fatalf("sent=%d deleted=%d, want the posted part rolled back once", sent.Load(), deleted.Load())
	}
}

// TestRunTransferKeepsOperationCode: when the deadline or a stop request ends the
// operation, the caller still gets the operation's own error code, not a bare
// transport error.
func TestRunTransferKeepsOperationCode(t *testing.T) {
	for _, tc := range []struct {
		name    string
		timeout time.Duration
		signal  bool
		want    error
	}{
		{"deadline", 2 * time.Second, false, context.DeadlineExceeded},
		{"sigterm", time.Minute, true, context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.signal && runtime.GOOS == "windows" {
				t.Skip("no SIGTERM delivery")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			srv := cluster.NewCluster(cluster.Options{})
			srv.Dispatch(2, "server")
			go func() { _ = srv.Up(ctx) }()
			select {
			case <-srv.Ready():
			case <-ctx.Done():
				t.Fatal("test server did not start")
			}
			client := telegram.NewClient(1, "hash", telegram.Options{
				PublicKeys:     srv.Keys(),
				Resolver:       srv.Resolver(),
				SessionStorage: &session.StorageMemory{},
				DCList:         srv.List(),
			})
			err := runTransfer(ctx, client, tc.timeout, func(ctx context.Context) error {
				if tc.signal {
					p, _ := os.FindProcess(os.Getpid())
					_ = p.Signal(syscall.SIGTERM)
				}
				<-ctx.Done()
				return fail("ERR_DOWNLOAD", ctx.Err())
			})
			if errCode(err) != "ERR_DOWNLOAD" || !errors.Is(err, tc.want) {
				t.Fatalf("got %v (%q)", err, errCode(err))
			}
		})
	}
}
