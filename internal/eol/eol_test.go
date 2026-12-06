package eol

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/FarukValjevac/stackexpiry/internal/testkit" // blocks the network
)

// recorded serves the API from testdata/<product>.json, redirects "node" like the real API, and counts requests.
type recorded struct {
	calls int
	down  bool
}

func (r *recorded) RoundTrip(req *http.Request) (*http.Response, error) {
	r.calls++
	if r.down {
		return nil, errors.New("network down")
	}
	name := path.Base(req.URL.Path)
	if name == "node" {
		h := http.Header{"Location": {"../nodejs/"}}
		return &http.Response{StatusCode: http.StatusMovedPermanently, Header: h, Body: http.NoBody, Request: req}, nil
	}
	f, err := os.Open(filepath.Join("testdata", name+".json"))
	if err != nil {
		return &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found", Body: http.NoBody, Request: req}, nil
	}
	return &http.Response{StatusCode: http.StatusOK, Body: f, Request: req}, nil
}

func testClient(t *testing.T) (*Client, *recorded) {
	t.Helper()
	rt := &recorded{}
	return &Client{
		HTTP:     &http.Client{Transport: rt},
		BaseURL:  "https://endoflife.date/api/v1",
		CacheDir: t.TempDir(),
		TTL:      time.Hour,
	}, rt
}

func TestNodejs18(t *testing.T) {
	c, _ := testClient(t)
	p, err := c.Product(context.Background(), "nodejs")
	if err != nil {
		t.Fatal(err)
	}
	if p.Label != "Node.js" || p.Link != "https://endoflife.date/nodejs" {
		t.Errorf("label, link = %q, %q", p.Label, p.Link)
	}
	r, ok := p.Release("18")
	if !ok {
		t.Fatal("no release 18")
	}
	if got := r.EOL.String(); got != "2025-04-30" {
		t.Errorf("EOL = %s, want 2025-04-30", got)
	}
	if r.Latest == "" || r.ReleaseDate.IsZero() {
		t.Errorf("latest %q, release date %s: want both set", r.Latest, r.ReleaseDate)
	}
}

func TestAliasFollowsRedirect(t *testing.T) {
	c, _ := testClient(t)
	p, err := c.Product(context.Background(), "Node")
	if err != nil || p.Name != "nodejs" {
		t.Fatalf("got %v, %v; want nodejs", p, err)
	}
}

func TestCacheWithinTTL(t *testing.T) {
	c, rt := testClient(t)
	for range 2 {
		if _, err := c.Product(context.Background(), "python"); err != nil {
			t.Fatal(err)
		}
	}
	if rt.calls != 1 {
		t.Errorf("API calls = %d, want 1", rt.calls)
	}
}

func TestStaleCacheWhenAPIDown(t *testing.T) {
	c, rt := testClient(t)
	if _, err := c.Product(context.Background(), "python"); err != nil {
		t.Fatal(err)
	}
	c.TTL = 0 // everything is stale now
	rt.down = true
	p, err := c.Product(context.Background(), "python")
	if err != nil || p.Name != "python" {
		t.Fatalf("got %v, %v; want the stale python entry", p, err)
	}
}

func TestUnknownProduct(t *testing.T) {
	c, _ := testClient(t)
	for _, name := range []string{"nosuchproduct", "../etc/passwd", ""} {
		_, err := c.Product(context.Background(), name)
		if !errors.Is(err, ErrUnknownProduct) {
			t.Errorf("%q: err = %v, want ErrUnknownProduct", name, err)
		}
	}
}

func TestAPIDownWithoutCacheUsesSnapshot(t *testing.T) {
	c, rt := testClient(t)
	rt.down = true
	if p, err := c.Product(context.Background(), "python"); err != nil || p.Name != "python" {
		t.Errorf("got %v, %v; want python from the snapshot", p, err)
	}
	// Not in the snapshot either: the network error explains what went wrong.
	if _, err := c.Product(context.Background(), "not-a-real-product"); err == nil || !strings.Contains(err.Error(), "network down") {
		t.Errorf("err = %v, want the network error", err)
	}
}

func TestOffline(t *testing.T) {
	c, rt := testClient(t)
	c.Offline = true
	p, err := c.Product(context.Background(), "node")
	if err != nil || p.Name != "nodejs" {
		t.Fatalf("got %v, %v; want nodejs from the snapshot", p, err)
	}
	if r, _ := p.Release("18"); r.EOL.String() != "2025-04-30" {
		t.Errorf("Node.js 18 EOL = %s, want 2025-04-30", r.EOL)
	}
	if _, err := c.Product(context.Background(), "nosuchproduct"); !errors.Is(err, ErrUnknownProduct) {
		t.Errorf("err = %v, want ErrUnknownProduct", err)
	}
	if rt.calls != 0 {
		t.Errorf("API calls = %d, want 0", rt.calls)
	}
}

func TestSnapshot(t *testing.T) {
	s, err := LoadSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Products) < 400 || s.GeneratedAt == "" {
		t.Errorf("snapshot: %d products, generated %q", len(s.Products), s.GeneratedAt)
	}
	if len(snapshotGz) > 512<<10 {
		t.Errorf("snapshot is %d KB, keep it under 512 KB", len(snapshotGz)>>10)
	}
}

func TestDateRoundTrip(t *testing.T) {
	var r Release
	if err := r.EOL.UnmarshalJSON([]byte("null")); err != nil || !r.EOL.IsZero() || r.EOL.String() != "unknown" {
		t.Errorf("null date: %v, %s", err, r.EOL)
	}
	b, _ := r.EOL.MarshalJSON()
	if string(b) != "null" {
		t.Errorf("zero date marshals to %s", b)
	}
	if _, err := Decode(io.NopCloser(strings.NewReader("{"))); err == nil {
		t.Error("broken JSON: want an error")
	}
}
