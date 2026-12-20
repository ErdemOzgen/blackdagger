package logforward

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ErdemOzgen/blackdagger/internal/management"
	"github.com/stretchr/testify/require"
)

func TestAsyncSinkR08Management(t *testing.T) {
	dir := t.TempDir()
	_, err := management.Open(dir)
	require.NoError(t, err)
	file := filepath.Join(dir, "sources.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"selected":"one","runs":[{"repo":"one","expired":true}]}`), 0600))
	sink := &blockingSink{started: make(chan struct{}, 1), release: make(chan struct{})}
	a := NewAsyncSink(sink, AsyncOptions{QueueSize: 1, SourcesDirectory: dir})
	defer func() { close(sink.release); require.NoError(t, a.Close(context.Background())) }()
	require.NoError(t, a.Forward(context.Background(), Record{}))
	<-sink.started
	require.NoError(t, a.Forward(context.Background(), Record{}))
	for range 10 {
		require.ErrorIs(t, a.Forward(context.Background(), Record{Line: "QA_PRIVATE_47"}), ErrQueueFull)
	}
	require.Eventually(t, func() bool {
		data, _ := os.ReadFile(file)
		var s struct{ Dropped int }
		return json.Unmarshal(data, &s) == nil && s.Dropped == 10
	}, 4*time.Second, 30*time.Millisecond)
	app := management.New(dir, "127.0.0.1:8080", "/")
	home := httptest.NewRecorder()
	app.ServeHTTP(home, httptest.NewRequest("GET", "http://"+app.Host+"/", nil))
	req := httptest.NewRequest("GET", "http://"+app.Host+"/api/v2/sources", nil)
	req.AddCookie(home.Result().Cookies()[0])
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	require.Equal(t, 200, rec.Code)
	require.NotContains(t, rec.Body.String(), "QA_PRIVATE")
	var body struct {
		Sources struct {
			Delivery, Artifact string
			Dropped            int
			APIReady           bool
		}
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Equal(t, "expired", body.Sources.Artifact)
	require.Equal(t, "degraded", body.Sources.Delivery)
	require.True(t, body.Sources.APIReady)
	require.Equal(t, 10, body.Sources.Dropped)
}

func TestAsyncSinkR08RefuseInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sources.json")
	require.NoError(t, os.WriteFile(path, []byte("malformed"), 0600))
	require.Error(t, saveDrops(dir, 10))
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "malformed", string(b))
	require.Error(t, saveDrops(".", 1))
}
