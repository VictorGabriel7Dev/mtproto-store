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
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

// envInt reads a positive integer from an environment variable, falling back to
// def when unset or invalid. Used for the tunable transfer knobs below.
func envInt(name string, def int) int {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}

// Tunable transfer knobs (env), with safe defaults. A host can raise threads or
// part size for throughput, or extend the timeout for very large transfers on a
// slow link.
func cfgThreads() int  { return envInt("MTPROTO_STORE_THREADS", 4) }
func cfgPartSize() int { return envInt("MTPROTO_STORE_PART_KB", 512) * 1024 }
func cfgOpTimeout() time.Duration {
	return time.Duration(envInt("MTPROTO_STORE_TIMEOUT_SEC", 1800)) * time.Second
}

// An upload that hits its deadline still has to delete the parts it already posted.
// The first two bound that cleanup and rollbackGrace, longer than both, is how far
// the connection outlives the operation deadline so the cleanup can be delivered.
const (
	lostManifestTimeout = 10 * time.Second
	rollbackTimeout     = 30 * time.Second
	rollbackGrace       = 45 * time.Second
)

// runClient connects and runs f until it returns, timeout passes or the host asks the
// process to stop (SIGTERM or Ctrl+C). The last two only cancel f's context: the
// connection stays up for rollbackGrace more, since client.Run tears the transport down
// as soon as its own context ends and f would have nothing left to clean up with. While
// still connecting there is nothing to clean up, so both end it at once. A second signal
// terminates the process immediately.
func runClient(parent context.Context, client *telegram.Client, timeout time.Duration, f func(ctx context.Context) error) error {
	return runClientWithin(parent, client, timeout, timeout, f)
}

// runClientWithin is runClient with a separate, shorter limit for the connection itself.
func runClientWithin(parent context.Context, client *telegram.Client, connect, timeout time.Duration, f func(ctx context.Context) error) error {
	connect = min(connect, timeout)
	deadline := time.Now().Add(timeout)
	connCtx, cancel := context.WithDeadline(parent, deadline.Add(rollbackGrace))
	defer cancel()
	sigCtx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Either f starts or the attempt is given up, never both.
	const connecting, running, givenUp = 0, 1, 2
	var state atomic.Int32
	gaveUp := make(chan struct{})
	giveUp := func() {
		if state.CompareAndSwap(connecting, givenUp) {
			cancel()
			close(gaveUp)
		}
	}
	defer context.AfterFunc(sigCtx, func() {
		stop() // back to the default action for the next signal
		giveUp()
	})()
	defer time.AfterFunc(connect, giveUp).Stop()

	var opErr error
	done := make(chan error, 1)
	go func() {
		done <- client.Run(connCtx, func(ctx context.Context) error {
			if !state.CompareAndSwap(connecting, running) {
				return context.Canceled
			}
			opCtx, opCancel := context.WithDeadline(ctx, deadline)
			defer opCancel()
			defer context.AfterFunc(sigCtx, opCancel)()
			opErr = f(opCtx)
			return opErr
		})
	}()
	select {
	case err := <-done:
		switch {
		case opErr != nil: // the cause, with its code; client.Run may report only the aftermath
			return opErr
		case err != nil || state.Load() == running:
			return err
		}
	case <-gaveUp: // client.Run can take half a minute to let go of a silent server
	}
	if sigCtx.Err() != nil {
		return fmt.Errorf("stopped while connecting: %w", sigCtx.Err())
	}
	return fmt.Errorf("could not reach Telegram within %s: %w", connect, context.DeadlineExceeded)
}

// ctxReader fails with the context's error once it is done, so hashing or encrypting a
// large local file stops promptly.
type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// interruptible also unblocks a Read already waiting on r (a stalled producer on stdin)
// when ctx ends. The abandoned read is left to the process exit.
func interruptible(ctx context.Context, r io.Reader) (io.Reader, func()) {
	pr, pw := io.Pipe()
	go func() {
		_, err := io.Copy(pw, r)
		_ = pw.CloseWithError(err) // nil => plain EOF
	}()
	stop := context.AfterFunc(ctx, func() { _ = pw.CloseWithError(context.Cause(ctx)) })
	return pr, func() { stop(); _ = pr.Close() }
}

// ctxWriter gives up on a Write still waiting for w (a stalled reader on stdout) when ctx
// ends. The abandoned write works on its own copy and is left to the process exit.
type ctxWriter struct {
	ctx context.Context
	w   io.Writer
}

func (c ctxWriter) Write(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	type result struct {
		n   int
		err error
	}
	done := make(chan result, 1)
	buf := bytes.Clone(p)
	go func() {
		n, err := c.w.Write(buf)
		done <- result{n, err}
	}()
	select {
	case r := <-done:
		return r.n, r.err
	case <-c.ctx.Done():
		return 0, c.ctx.Err()
	}
}

// validateTransferConfig fails fast with a clear message when the tunable transfer
// knobs are set to values Telegram will reject, instead of surfacing them as an
// opaque ERR_UPLOAD/ERR_DOWNLOAD deep in a transfer. MTPROTO_STORE_PART_KB must be a
// divisor of 512 that is also a multiple of 4 (valid for both upload and download:
// 4, 8, 16, 32, 64, 128, 256 or 512); MTPROTO_STORE_CHUNK_MB must not push a part
// document past maxDocParts at the configured part size.
func validateTransferConfig() error {
	partKB := envInt("MTPROTO_STORE_PART_KB", 512)
	if partKB < 4 || 512%partKB != 0 || partKB%4 != 0 {
		return fmt.Errorf("MTPROTO_STORE_PART_KB=%d invalid: must be one of 4, 8, 16, 32, 64, 128, 256, 512", partKB)
	}
	partSize := int64(partKB) * 1024
	chunk := cfgChunkSize()
	if parts := (chunk + partSize - 1) / partSize; parts > maxDocParts {
		return fmt.Errorf("MTPROTO_STORE_CHUNK_MB too large: %d-byte chunk at %d KiB parts needs %d parts (max %d); lower MTPROTO_STORE_CHUNK_MB or raise MTPROTO_STORE_PART_KB", chunk, partKB, parts, maxDocParts)
	}
	return nil
}

// floodWaitMiddleware transparently honors Telegram's FLOOD_WAIT: on a rate-limit
// error it sleeps the server-requested duration (plus a small margin) and retries,
// so a long bulk transfer survives throttling instead of aborting on the first
// throttle. Bounded by a retry count and a per-wait cap so it can never hang.
func floodWaitMiddleware(maxRetries int, maxWait time.Duration) telegram.Middleware {
	return telegram.MiddlewareFunc(func(next tg.Invoker) telegram.InvokeFunc {
		return func(ctx context.Context, input bin.Encoder, output bin.Decoder) error {
			for attempt := 0; ; attempt++ {
				err := next.Invoke(ctx, input, output)
				if err == nil {
					return nil
				}
				d, ok := tgerr.AsFloodWait(err)
				if !ok || attempt >= maxRetries || d > maxWait {
					return err
				}
				t := time.NewTimer(d + time.Second)
				select {
				case <-t.C:
				case <-ctx.Done():
					t.Stop()
					return ctx.Err()
				}
			}
		}
	})
}

// clientMiddlewares is the middleware stack wrapping every RPC.
func clientMiddlewares() []telegram.Middleware {
	return []telegram.Middleware{
		floodWaitMiddleware(5, 5*time.Minute),
	}
}
