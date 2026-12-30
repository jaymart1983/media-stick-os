package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jaymart1983/media-stick-os/internal/mpv"
)

type fakePlayer struct {
	lastPlay mpv.PlayRequest
	lastCmd  []any
	stopped  bool
	status   mpv.Status
}

func (f *fakePlayer) Play(_ context.Context, req mpv.PlayRequest) error {
	f.lastPlay = req
	f.status = mpv.Status{Playing: true, URL: req.URL, Title: req.Title}
	return nil
}

func (f *fakePlayer) Stop(_ context.Context) error {
	f.stopped = true
	f.status = mpv.Status{}
	return nil
}

func (f *fakePlayer) SendCommand(_ context.Context, command ...any) (any, error) {
	f.lastCmd = command
	return nil, nil
}

func (f *fakePlayer) Status(_ context.Context) mpv.Status {
	return f.status
}

func TestBridgeEndpoints(t *testing.T) {
	fp := &fakePlayer{}
	srv := NewServer(fp, "rpi4")

	// Health + CORS
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("unexpected health response: code=%d cors=%q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}

	// Play
	body, _ := json.Marshal(mpv.PlayRequest{
		URL:          "https://media.example.com/stream/1.mkv",
		Title:        "Test Episode",
		StartSeconds: 15,
	})
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/play", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/play code=%d body=%s", rec.Code, rec.Body.String())
	}
	if fp.lastPlay.URL != "https://media.example.com/stream/1.mkv" {
		t.Fatalf("unexpected lastPlay: %+v", fp.lastPlay)
	}

	// Status
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	var st mpv.Status
	_ = json.NewDecoder(rec.Body).Decode(&st)
	if !st.Playing || st.Title != "Test Episode" {
		t.Fatalf("unexpected status: %+v", st)
	}

	// Seek
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/seek", bytes.NewBufferString(`{"seconds":30,"relative":true}`)))
	if rec.Code != http.StatusOK || len(fp.lastCmd) != 3 || fp.lastCmd[0] != "seek" {
		t.Fatalf("unexpected seek: code=%d cmd=%v", rec.Code, fp.lastCmd)
	}

	// Stop
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/stop", nil))
	if rec.Code != http.StatusOK || !fp.stopped {
		t.Fatalf("unexpected stop: code=%d stopped=%v", rec.Code, fp.stopped)
	}
}
