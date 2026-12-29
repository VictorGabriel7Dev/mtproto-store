package main

import (
	"bytes"
	"context"
	"errors"
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgtest"
	"github.com/gotd/td/tgtest/cluster"
)

// fileServer answers upload.getFile from memory over a simulated link: every answer
// takes rtt, and answers share rate bytes per second (0 means unlimited).
type fileServer struct {
	data    []byte
	rtt     time.Duration
	rate    int
	jitter  bool          // answers arrive out of order
	options []tg.DCOption // extra addresses the server announces

	link     sync.Mutex
	requests atomic.Int32
}

func (fs *fileServer) handle(s *tgtest.Server, r *tgtest.Request) error {
	var req tg.UploadGetFileRequest
	if err := req.Decode(r.Buf); err != nil {
		return err
	}
	if req.Limit != probeSize {
		fs.requests.Add(1)
	}
	id := *r
	go func() {
		wait := fs.rtt
		if fs.jitter {
			wait += time.Duration(rand.Intn(40)) * time.Millisecond
		}
		time.Sleep(wait)
		from := min(req.Offset, int64(len(fs.data)))
		part := fs.data[from:min(from+int64(req.Limit), int64(len(fs.data)))]
		if fs.rate > 0 {
			fs.link.Lock()
			time.Sleep(time.Duration(len(part)) * time.Second / time.Duration(fs.rate))
			fs.link.Unlock()
		}
		_ = s.SendResult(&id, &tg.UploadFile{Type: &tg.StorageFilePartial{}, Bytes: part})
	}()
	return nil
}

// withFileServer runs f with a client connected to fs.
func withFileServer(t *testing.T, fs *fileServer, f func(ctx context.Context, client *telegram.Client, doc *tg.Document) error) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	srv := cluster.NewCluster(cluster.Options{Config: tg.Config{DCOptions: fs.options}})
	d := srv.Dispatch(2, "server")
	d.HandleFunc(tg.UploadGetFileRequestTypeID, fs.handle)
	go func() { _ = srv.Up(ctx) }()
	select {
	case <-srv.Ready():
	case <-ctx.Done():
		t.Fatal("test server did not start")
	}
	client := telegram.NewClient(1, "hash", telegram.Options{
		PublicKeys: srv.Keys(), Resolver: srv.Resolver(), SessionStorage: &session.StorageMemory{}, DCList: srv.List(),
	})
	return client.Run(ctx, func(ctx context.Context) error {
		return f(ctx, client, &tg.Document{ID: 1, AccessHash: 1, DCID: 2, Size: int64(len(fs.data))})
	})
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.New(rand.NewSource(1)).Read(b)
	return b
}

// TestFetchKeepsOrder: parts answered out of order are written in sequence, each one
// requested once, also when the size is not a multiple of the part size.
func TestFetchKeepsOrder(t *testing.T) {
	for _, size := range []int{1, 512 << 10, 6<<20 + 12345} {
		fs := &fileServer{data: randomBytes(size), rtt: 5 * time.Millisecond, jitter: true}
		var out bytes.Buffer
		err := withFileServer(t, fs, func(ctx context.Context, c *telegram.Client, doc *tg.Document) error {
			return newFetcher(c).fetch(ctx, doc, &out)
		})
		if err != nil {
			t.Fatalf("size %d: %v", size, err)
		}
		if !bytes.Equal(out.Bytes(), fs.data) {
			t.Fatalf("size %d: content differs", size)
		}
		if want := int32((size + 512<<10 - 1) / (512 << 10)); fs.requests.Load() != want {
			t.Errorf("size %d: %d requests, want %d", size, fs.requests.Load(), want)
		}
	}
}

// TestFetchShortDocument: a document that ends early is an error, not a short file.
func TestFetchShortDocument(t *testing.T) {
	fs := &fileServer{data: randomBytes(1 << 20)}
	err := withFileServer(t, fs, func(ctx context.Context, c *telegram.Client, doc *tg.Document) error {
		doc.Size += 3 << 20
		return newFetcher(c).fetch(ctx, doc, &bytes.Buffer{})
	})
	if err == nil {
		t.Fatal("a truncated document was accepted")
	}
}

// TestFetchShortDocumentSlowLink: the parts that wait behind the missing one must not keep
// the download open until its deadline.
func TestFetchShortDocumentSlowLink(t *testing.T) {
	fs := &fileServer{data: randomBytes(700 << 10), rtt: 1100 * time.Millisecond}
	start := time.Now()
	err := withFileServer(t, fs, func(ctx context.Context, c *telegram.Client, doc *tg.Document) error {
		doc.Size += 4 << 20
		return newFetcher(c).fetch(ctx, doc, &bytes.Buffer{})
	})
	if err == nil || errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 30*time.Second {
		t.Fatalf("got %v after %s", err, time.Since(start))
	}
}

// TestFetchWithoutMediaServers: a network that blocks only the media addresses falls back
// to the main connection.
func TestFetchWithoutMediaServers(t *testing.T) {
	fs := &fileServer{data: randomBytes(1 << 20), options: []tg.DCOption{
		{ID: 2, MediaOnly: true, Static: true, IPAddress: "127.0.0.1", Port: 1},
	}}
	var out bytes.Buffer
	err := withFileServer(t, fs, func(ctx context.Context, c *telegram.Client, doc *tg.Document) error {
		return newFetcher(c).fetch(ctx, doc, &out)
	})
	if err != nil || !bytes.Equal(out.Bytes(), fs.data) {
		t.Fatalf("got %v, %d bytes", err, out.Len())
	}
}

// TestFetchStops: a failing consumer or a deadline ends the download promptly.
func TestFetchStops(t *testing.T) {
	fs := &fileServer{data: randomBytes(8 << 20), rtt: 50 * time.Millisecond}
	full := errors.New("disk full")
	err := withFileServer(t, fs, func(ctx context.Context, c *telegram.Client, doc *tg.Document) error {
		return newFetcher(c).fetch(ctx, doc, failingWriter{full})
	})
	if !errors.Is(err, full) {
		t.Fatalf("got %v", err)
	}
	err = withFileServer(t, fs, func(ctx context.Context, c *telegram.Client, doc *tg.Document) error {
		ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
		defer cancel()
		return newFetcher(c).fetch(ctx, doc, &bytes.Buffer{})
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v", err)
	}
}

// slowWriter records how far the server got ahead of what has been written.
type slowWriter struct {
	fs      *fileServer
	written int32
	most    int32
}

func (s *slowWriter) Write(p []byte) (int, error) {
	time.Sleep(30 * time.Millisecond)
	s.most = max(s.most, s.fs.requests.Load()-s.written)
	s.written++
	return len(p), nil
}

// TestFetchHoldsBack: a slow consumer holds the download back, so memory stays bounded.
func TestFetchHoldsBack(t *testing.T) {
	fs := &fileServer{data: randomBytes(16 << 20)}
	w := &slowWriter{fs: fs}
	err := withFileServer(t, fs, func(ctx context.Context, c *telegram.Client, doc *tg.Document) error {
		return newFetcher(c).fetch(ctx, doc, w)
	})
	if err != nil {
		t.Fatal(err)
	}
	if limit := int32(cfgThreads()); w.most > limit {
		t.Fatalf("%d parts ahead of the consumer, limit %d", w.most, limit)
	}
}

// TestFetchPacing: the number of parallel parts follows the speed of the link.
func TestFetchPacing(t *testing.T) {
	f := &fetcher{ahead: 1, maxAhead: 4}
	for range 20 {
		f.adapt(100*time.Millisecond, nil)
	}
	if f.ahead != 4 {
		t.Fatalf("fast link: %d parts, want 4", f.ahead)
	}
	f.adapt(2*time.Second, nil)
	if f.ahead != 4 {
		t.Fatalf("steady link: %d parts, want 4", f.ahead)
	}
	f.adapt(time.Millisecond, errors.New("throttled"))
	f.adapt(5*time.Second, nil)
	f.adapt(5*time.Second, nil)
	if f.ahead != 1 {
		t.Fatalf("slow link: %d parts, want 1", f.ahead)
	}
}
