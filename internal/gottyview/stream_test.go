package gottyview

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yudai/gotty/webtty"
	"go.uber.org/goleak"
)

type recorder struct {
	*httptest.ResponseRecorder
	cancel context.CancelFunc
}

func (recorder) SetWriteDeadline(time.Time) error { return nil }
func (w recorder) Flush()                         { w.ResponseRecorder.Flush(); w.cancel() }

func TestGoTTYFrameAndShutdown(t *testing.T) {
	defer goleak.VerifyNone(t, goleak.IgnoreCurrent())
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	w := recorder{httptest.NewRecorder(), cancel}
	r := httptest.NewRequestWithContext(ctx, "GET", "/system-terminal", nil)
	Serve(w, r, time.Now().Add(-10*time.Second), func(emit func(*Counts) error) error { return emit(&Counts{Total: 1, Unknown: 1}) })
	raw := strings.TrimSpace(w.Body.String())
	marker := "data: " + string(webtty.Output)
	if !strings.HasPrefix(raw, marker) || !w.Flushed || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing WebTTY output")
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(raw, marker))
	var s sample
	if err != nil || json.Unmarshal(data, &s) != nil || s.Uptime < 10 || s.Goroutines == 0 || s.Workflows == nil || s.Workflows.Unknown != 1 {
		t.Fatal("invalid snapshot")
	}
	if n, err := (source{}).Write([]byte("input")); n != 0 || err != io.ErrClosedPipe {
		t.Fatal("input accepted")
	}
}

func TestGoTTYRequestBoundary(t *testing.T) {
	t.Setenv("BLACKDAGGER_GOTTY_ENABLED", "")
	if Enabled() {
		t.Fatal("enabled without opt-in")
	}
	r := httptest.NewRequest("GET", "/system-terminal", nil)
	if Valid(r) {
		t.Fatal("missing stream accept")
	}
	r.Header.Set("Accept", "text/event-stream")
	if !Valid(r) {
		t.Fatal("expected stream")
	}
	for name, value := range map[string]string{"Upgrade": "websocket", "Sec-Fetch-Site": "same-site"} {
		r.Header.Set(name, value)
		if Valid(r) {
			t.Error(name)
		}
		r.Header.Del(name)
	}
	r.ContentLength = -1
	if Valid(r) {
		t.Fatal("accepted request body")
	}
	r.ContentLength = 1
	if Valid(r) {
		t.Fatal("accepted fixed-length input")
	}
	r.ContentLength = 0
	r.TransferEncoding = []string{"chunked"}
	if Valid(r) {
		t.Fatal("accepted chunked input")
	}
}

func TestGoTTYLimit(t *testing.T) {
	for range cap(slots) {
		slots <- struct{}{}
		defer func() { <-slots }()
	}
	w := httptest.NewRecorder()
	Serve(w, httptest.NewRequest("GET", "/", nil), time.Now(), nil)
	if w.Code != 429 {
		t.Fatal("no stream limit")
	}
}

func TestGoTTYConcurrentStreamsCleanRelease(t *testing.T) {
	defer goleak.VerifyNone(t, goleak.IgnoreCurrent())
	const maxSlots = 8
	ready := make(chan struct{}, maxSlots)
	cancels := make([]context.CancelFunc, maxSlots)
	done := make(chan struct{}, maxSlots)
	for i := range maxSlots {
		ctx, cancel := context.WithCancel(context.Background())
		cancels[i] = cancel
		go func(c context.Context) {
			defer func() { done <- struct{}{} }()
			w := recorder{httptest.NewRecorder(), func() {}}
			r := httptest.NewRequestWithContext(c, "GET", "/system-terminal", nil)
			first := true
			Serve(w, r, time.Now(), func(emit func(*Counts) error) error {
				if first {
					first = false
					ready <- struct{}{}
				}
				return emit(nil)
			})
		}(ctx)
	}
	for range maxSlots {
		<-ready
	}
	w9 := httptest.NewRecorder()
	Serve(w9, httptest.NewRequest("GET", "/system-terminal", nil), time.Now(), nil)
	if w9.Code != 429 {
		t.Fatalf("expected 9th stream 429, got %d", w9.Code)
	}
	for _, cancel := range cancels {
		cancel()
	}
	for range maxSlots {
		<-done
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	wAfter := recorder{httptest.NewRecorder(), cancel}
	Serve(wAfter, httptest.NewRequestWithContext(ctx, "GET", "/system-terminal", nil), time.Now(), func(emit func(*Counts) error) error { return emit(nil) })
	if wAfter.Code != 200 {
		t.Fatalf("expected slot reuse after close, got %d", wAfter.Code)
	}
}
