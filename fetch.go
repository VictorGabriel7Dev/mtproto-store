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
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"
)

// A full round of parts answered within fastPart lets the download ask for one more at a
// time; one slower than slowPart halves that. The library resends a request left unanswered for
// 5 seconds, so on a slow link a fixed number of parallel parts would queue behind each
// other and be fetched twice.
const (
	fastPart = time.Second
	slowPart = 3 * time.Second

	routeProbe = 10 * time.Second
	probeSize  = 4096
)

// fetcher downloads stored documents in order, several parts at a time. One fetcher
// serves a whole command, so what it learned about the link carries over between the
// documents of a split object.
type fetcher struct {
	client   *telegram.Client
	api      *tg.Client
	partSize int
	maxAhead int

	routes map[int]*tg.Client // by data center, once probed

	mu    sync.Mutex
	ahead int // parts requested or held beyond the last one written
	fast  int // parts in a row answered within fastPart
}

func newFetcher(client *telegram.Client) *fetcher {
	return &fetcher{client: client, api: client.API(), partSize: cfgPartSize(), maxAhead: cfgThreads(), ahead: 1,
		routes: map[int]*tg.Client{}}
}

// fetch writes the document to w sequentially.
func (f *fetcher) fetch(ctx context.Context, doc *tg.Document, w io.Writer) error {
	return f.fetchVia(ctx, f.route(ctx, doc), doc, w)
}

// route picks the connection for a document. File connections use the media addresses of
// its data center, where downloads are not capped as they are on the main connection. A
// network may block those addresses alone, and connecting then retries without an error,
// so they are used only after they answered a small request in time.
func (f *fetcher) route(ctx context.Context, doc *tg.Document) *tg.Client {
	if rpc := f.routes[doc.DCID]; rpc != nil {
		return rpc
	}
	rpc := f.api
	probeCtx, cancel := context.WithTimeout(ctx, routeProbe)
	defer cancel()
	if inv, err := f.client.FileDC(probeCtx, doc.DCID); err == nil {
		media := tg.NewClient(inv)
		if _, err := media.UploadGetFile(probeCtx, &tg.UploadGetFileRequest{Location: location(doc), Limit: probeSize}); err == nil {
			rpc = media
		}
	}
	f.routes[doc.DCID] = rpc
	return rpc
}

func location(doc *tg.Document) *tg.InputDocumentFileLocation {
	return &tg.InputDocumentFileLocation{ID: doc.ID, AccessHash: doc.AccessHash, FileReference: doc.FileReference}
}

func (f *fetcher) fetchVia(ctx context.Context, rpc *tg.Client, doc *tg.Document, w io.Writer) error {
	win := &window{f: f, w: w, held: map[int64][]byte{}, moved: make(chan struct{})}
	_, err := downloader.NewDownloader().WithPartSize(f.partSize).
		Download(windowedClient{Client: rpc, win: win, size: doc.Size}, location(doc)).
		WithThreads(f.maxAhead).WithSize(doc.Size).
		Parallel(ctx, win)
	if err != nil {
		return err
	}
	if win.next != doc.Size {
		return fmt.Errorf("document ended at %d of %d bytes", win.next, doc.Size)
	}
	return nil
}

// adapt adjusts how many parts are asked for at a time to the speed of the link. A
// failed part (throttled, or its connection closed) counts as a slow one.
func (f *fetcher) adapt(took time.Duration, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case err != nil || took > slowPart:
		f.ahead, f.fast = max(f.ahead/2, 1), 0
	case took > fastPart:
		f.fast = 0
	default:
		if f.fast++; f.fast >= f.ahead {
			f.ahead, f.fast = min(f.ahead+1, f.maxAhead), 0
		}
	}
}

func (f *fetcher) limit() int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return int64(f.ahead) * int64(f.partSize)
}

// window puts parts that arrive in any order back in sequence. A part is only requested
// when it is close enough to the last byte written, which bounds the memory held for
// parts that arrived early and holds the download back when w is slow. The part w is
// waiting for is always allowed, so it cannot deadlock.
type window struct {
	f *fetcher
	w io.Writer

	mu    sync.Mutex
	next  int64            // everything before it has been written
	held  map[int64][]byte // parts that arrived early, by offset
	moved chan struct{}    // closed and replaced when next advances
}

// admit waits until the part at offset may be requested.
func (v *window) admit(ctx context.Context, offset int64) error {
	for {
		v.mu.Lock()
		next, moved := v.next, v.moved
		v.mu.Unlock()
		if offset <= next || offset < next+v.f.limit() {
			return nil
		}
		select {
		case <-moved:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// WriteAt is called by one goroutine at a time (the downloader's write loop).
func (v *window) WriteAt(p []byte, offset int64) (int, error) {
	if offset != v.next {
		v.held[offset] = p
		return len(p), nil
	}
	for part := p; part != nil; {
		if _, err := v.w.Write(part); err != nil {
			return 0, err
		}
		v.mu.Lock()
		v.next += int64(len(part))
		close(v.moved)
		v.moved = make(chan struct{})
		v.mu.Unlock()
		part = v.held[v.next]
		delete(v.held, v.next)
	}
	return len(p), nil
}

// windowedClient holds back part requests that are too far ahead and times the rest.
type windowedClient struct {
	*tg.Client
	win  *window
	size int64 // of the document
}

func (c windowedClient) UploadGetFile(ctx context.Context, req *tg.UploadGetFileRequest) (tg.UploadFileClass, error) {
	if err := c.win.admit(ctx, req.Offset); err != nil {
		return nil, err
	}
	start := time.Now()
	res, err := c.Client.UploadGetFile(ctx, req)
	if ctx.Err() == nil {
		c.win.f.adapt(time.Since(start), err)
	}
	// A short part before the end means that the rest will never come. The other parts
	// are waiting for it to be written, so it has to fail here.
	if file, ok := res.(*tg.UploadFile); ok && err == nil {
		if want := min(int64(req.Limit), c.size-req.Offset); int64(len(file.Bytes)) < want {
			return nil, fmt.Errorf("document ended at %d of %d bytes", req.Offset+int64(len(file.Bytes)), c.size)
		}
	}
	return res, err
}
