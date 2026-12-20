// Package gottyview streams a fixed, output-only source through GoTTY WebTTY.
// There is no terminal input transport, subprocess or secondary listener.
package gottyview

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"runtime/metrics"
	"time"

	"github.com/yudai/gotty/webtty"
)

//go:embed GoTTY-LICENSE.txt
var license string

func License(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, license)
}

func Enabled() bool { return os.Getenv("BLACKDAGGER_GOTTY_ENABLED") == "true" }

// Valid requires an explicit same-origin event stream. Authentication is
// enforced separately by the corresponding server before calling Serve.
func Valid(r *http.Request) bool {
	site := r.Header.Get("Sec-Fetch-Site")
	return r.Method == http.MethodGet && r.Header.Get("Accept") == "text/event-stream" &&
		(site == "" || site == "same-origin") && r.ContentLength == 0 &&
		len(r.TransferEncoding) == 0 && r.Header.Get("Upgrade") == "" && r.URL.RawQuery == "" && !r.URL.ForceQuery
}

// Counts deliberately cannot carry a workflow name, log line or identifier.
type Counts struct {
	Total, Running, Waiting, Succeeded, Failed, Cancelled, Idle, Unknown int
	Partial                                                              bool
}

type sample struct {
	UTC                                        string
	Platform                                   string
	Uptime, HeapBytes, Goroutines, Collections uint64
	Workflows                                  *Counts `json:",omitempty"`
}

func snapshot(start time.Time, counts *Counts) sample {
	stats := []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/sched/goroutines:goroutines"},
		{Name: "/gc/cycles/total:gc-cycles"},
	}
	metrics.Read(stats)
	now := time.Now()
	return sample{
		UTC:         now.UTC().Format("15:04:05"),
		Platform:    runtime.GOOS + "/" + runtime.GOARCH,
		Uptime:      uint64(max(now.Sub(start), 0) / time.Second),
		HeapBytes:   stats[0].Value.Uint64(),
		Goroutines:  stats[1].Value.Uint64(),
		Collections: stats[2].Value.Uint64(),
		Workflows:   counts,
	}
}

// No browser bytes can reach WebTTY. Its workers only see these channels,
// never the HTTP response, credentials or application state.
type output struct {
	ctx    context.Context
	frames chan string
}

func (o output) Read([]byte) (int, error) { <-o.ctx.Done(); return 0, io.EOF }
func (o output) Write(p []byte) (int, error) {
	if len(p) > 0 && p[0] == webtty.Output {
		select {
		case o.frames <- string(p):
		case <-o.ctx.Done():
			return 0, io.ErrClosedPipe
		}
	}
	return len(p), nil
}

type source struct {
	ctx     context.Context
	samples chan []byte
}

func (s source) Read(p []byte) (int, error) {
	select {
	case <-s.ctx.Done():
		return 0, io.EOF
	case line := <-s.samples:
		if len(line) > len(p) {
			return 0, io.ErrShortBuffer
		}
		return copy(p, line), nil
	}
}
func (source) Write([]byte) (int, error)            { return 0, io.ErrClosedPipe }
func (source) ResizeTerminal(int, int) error        { return io.ErrClosedPipe }
func (source) WindowTitleVariables() map[string]any { return nil }

var slots = make(chan struct{}, 8)

// Guard checks the active grant and calls emit once under the same lock as
// revocation. Returning an error ends the stream without sending error details.
type Guard func(emit func(*Counts) error) error

func Serve(w http.ResponseWriter, r *http.Request, start time.Time, guard Guard) {
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	default:
		http.Error(w, "Busy", http.StatusTooManyRequests)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	dst := output{ctx, make(chan string)}
	src := source{ctx, make(chan []byte)}
	tty, err := webtty.New(dst, src)
	if err != nil {
		http.Error(w, "Unavailable", http.StatusServiceUnavailable)
		return
	}
	go func() {
		defer cancel()
		_ = tty.Run(ctx)
	}()
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	controller := http.NewResponseController(w)
	emit := func(counts *Counts) error {
		data, err := json.Marshal(snapshot(start, counts))
		if err != nil {
			return err
		}
		select {
		case src.samples <- data:
		case <-ctx.Done():
			return ctx.Err()
		}
		var frame string
		select {
		case frame = <-dst.frames:
		case <-ctx.Done():
			return ctx.Err()
		}
		if err = controller.SetWriteDeadline(time.Now().Add(500 * time.Millisecond)); err != nil {
			return err
		}
		if _, err = fmt.Fprintf(w, "data: %s\n\n", frame); err != nil {
			return err
		}
		if err = controller.Flush(); err != nil {
			return err
		}
		return controller.SetWriteDeadline(time.Time{})
	}
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for ctx.Err() == nil && guard(emit) == nil {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
