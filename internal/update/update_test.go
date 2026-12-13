package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseAndCompare(t *testing.T) {
	for _, bad := range []string{"", "dev", "1.2", "1.2.3.4", "v1.2.x", "01.2.3", "1.2.3-", "0.1.0-dev+dirty", "1.2.3+build"} {
		if _, ok := ParseVersion(bad); ok {
			t.Errorf("ParseVersion(%q) accepted", bad)
		}
	}
	order := []string{"0.1.0-rc.1", "0.1.0-rc.2", "0.1.0-rc.10", "0.1.0", "v0.1.1", "0.2.0", "1.0.0"}
	for i := range order {
		for j := range order {
			a, _ := ParseVersion(order[i])
			b, _ := ParseVersion(order[j])
			want := sign(i - j)
			if got := a.Compare(b); got != want {
				t.Errorf("%s vs %s = %d, want %d", order[i], order[j], got, want)
			}
		}
	}
}

func TestEvaluate(t *testing.T) {
	cases := []struct {
		current, latest string
		available, dev  bool
	}{
		{"0.1.0", "v0.3.0", true, false},
		{"0.3.0", "v0.3.0", false, false},
		{"0.4.0", "v0.3.0", false, false}, // a build ahead of the release is not nagged
		{"dev", "v0.3.0", false, true},
		{"0.1.0-dev", "v0.3.0", false, true},
		{"0.1.0-dirty", "v0.3.0", false, true},
		{"0.3.0-rc.1", "v0.3.0", true, false},  // a prerelease moves to its release
		{"0.1.0", "v0.4.0-rc.1", false, false}, // prereleases are never offered
		{"0.1.0", "garbage", false, false},
	}
	for _, c := range cases {
		r := Evaluate(c.current, c.latest)
		if r.Available != c.available || r.Dev != c.dev {
			t.Errorf("Evaluate(%q, %q) = %+v", c.current, c.latest, r)
		}
	}
}

func TestDetect(t *testing.T) {
	cases := []struct {
		raw, resolved, home, mise string
		method                    Method
		certain                   bool
	}{
		{"/opt/homebrew/bin/explain", "/opt/homebrew/Cellar/shell-explain/0.3.0/bin/explain", "/Users/a", "", Homebrew, true},
		{"/home/linuxbrew/.linuxbrew/bin/explain", "/home/linuxbrew/.linuxbrew/Cellar/shell-explain/0.3.0/bin/explain", "/home/a", "", Homebrew, true},
		{"/Users/a/.local/share/mise/installs/github-ninegene-shell-explain/0.3.0/explain", "", "/Users/a", "", Mise, true},
		{"/data/m/installs/github-ninegene-shell-explain/0.3.0/explain", "", "/Users/a", "/data/m", Mise, true},
		{"/Users/a/.local/bin/explain", "/Users/a/.local/bin/explain", "/Users/a", "", Script, false},
		{"/Users/a/.local/bin/explain", "/Users/a/.local/share/mise/installs/x/0.3.0/explain", "/Users/a", "", Mise, true},
		{"/usr/local/bin/explain", "/usr/local/bin/explain", "/Users/a", "", Unknown, false},
		{"/Users/a/src/shell-explain/bin/explain", "/Users/a/src/shell-explain/bin/explain", "/Users/a", "", Unknown, false},
		{"/other/Cellar/other-tool/1/explain", "", "/Users/a", "", Unknown, false},
	}
	for _, c := range cases {
		got := Detect(c.raw, c.resolved, c.home, c.mise)
		if got.Method != c.method || got.Certain != c.certain {
			t.Errorf("Detect(%q, %q) = %+v, want %s certain=%v", c.raw, c.resolved, got, c.method, c.certain)
		}
	}
}

func TestNoticePerMethod(t *testing.T) {
	r := Result{Current: "0.1.0", Latest: "v0.3.0", Available: true}
	check := func(inst Install, want []string, notWant []string) {
		t.Helper()
		got := Notice(r, inst)
		for _, w := range append(want, "v0.1.0 -> v0.3.0", PageURL) {
			if !strings.Contains(got, w) {
				t.Errorf("%s notice lacks %q:\n%s", inst.Method, w, got)
			}
		}
		for _, w := range notWant {
			if strings.Contains(got, w) {
				t.Errorf("%s notice should not contain %q:\n%s", inst.Method, w, got)
			}
		}
	}
	check(Install{Method: Homebrew, Certain: true}, []string{"brew update && brew upgrade ninegene/tap/shell-explain", "lag"}, []string{"mise upgrade", "install.sh"})
	check(Install{Method: Mise, Certain: true}, []string{"mise upgrade github:ninegene/shell-explain", "@latest"}, []string{"brew", "install.sh"})
	check(Install{Method: Script}, []string{"install.sh | sh -s -- --force", "a guess", "SHA-256"}, []string{"brew", "mise upgrade"})
	check(Install{Method: Unknown}, []string{"brew update", "mise upgrade", "install.sh | sh -s -- --force", "could not tell"}, nil)
}

type fakeSite struct {
	hits     atomic.Int32
	location string
	status   int
	delay    time.Duration
}

func (f *fakeSite) server(t *testing.T) *httptest.Server {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		if len(r.Cookies()) != 0 || r.Header.Get("Authorization") != "" || r.Header.Get("User-Agent") != "explain-update-check" {
			t.Errorf("request carries identifiers: %v", r.Header)
		}
		time.Sleep(f.delay)
		if f.location != "" {
			w.Header().Set("Location", f.location)
		}
		w.WriteHeader(f.status)
	}))
	t.Cleanup(s.Close)
	return s
}

func newChecker(t *testing.T, url string, now *time.Time) Checker {
	return Checker{URL: url, CacheFile: filepath.Join(t.TempDir(), "cache", "update-check.json"), Now: func() time.Time { return *now }}
}

func TestLatestRedirectCacheAndExpiry(t *testing.T) {
	site := &fakeSite{location: "https://github.com/ninegene/shell-explain/releases/tag/v0.3.0", status: 302}
	srv := site.server(t)
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	c := newChecker(t, srv.URL, &now)
	ctx := context.Background()

	if tag, err := c.Latest(ctx, false); err != nil || tag != "v0.3.0" {
		t.Fatalf("Latest = %q, %v", tag, err)
	}
	now = now.Add(23 * time.Hour)
	site.location = "https://github.com/ninegene/shell-explain/releases/tag/v0.4.0"
	if tag, _ := c.Latest(ctx, false); tag != "v0.3.0" || site.hits.Load() != 1 {
		t.Fatalf("cache hit expected: %q, %d requests", tag, site.hits.Load())
	}
	if tag, ok := c.Cached(); !ok || tag != "v0.3.0" {
		t.Fatalf("Cached = %q, %v", tag, ok)
	}
	now = now.Add(2 * time.Hour) // 25 h: expired
	if tag, err := c.Latest(ctx, false); err != nil || tag != "v0.4.0" || site.hits.Load() != 2 {
		t.Fatalf("expired cache should refresh: %q %v %d", tag, err, site.hits.Load())
	}
	if tag, _ := c.Latest(ctx, true); tag != "v0.4.0" || site.hits.Load() != 3 {
		t.Fatalf("force should skip the cache: %d requests", site.hits.Load())
	}
}

func TestLatestFailuresAreQuietAndRetriedLater(t *testing.T) {
	bad := map[string]*fakeSite{
		"prerelease": {location: "https://github.com/x/y/releases/tag/v0.4.0-rc.1", status: 302},
		"malformed":  {location: "::not a url", status: 302},
		"wrong path": {location: "https://github.com/x/y/pull/3", status: 302},
		"no tag":     {location: "https://github.com/x/y/releases/tag/nightly", status: 302},
		"not 3xx":    {status: 200},
		"rate limit": {status: 429},
	}
	for name, site := range bad {
		srv := site.server(t)
		now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
		c := newChecker(t, srv.URL, &now)
		if tag, err := c.Latest(context.Background(), false); err == nil || tag != "" {
			t.Errorf("%s: want error, got %q %v", name, tag, err)
		}
		// Within an hour it does not ask again.
		now = now.Add(10 * time.Minute)
		if _, err := c.Latest(context.Background(), false); err != ErrSkipped || site.hits.Load() != 1 {
			t.Errorf("%s: want ErrSkipped without a request, got %v after %d", name, err, site.hits.Load())
		}
		now = now.Add(time.Hour)
		c.Latest(context.Background(), false)
		if site.hits.Load() != 2 {
			t.Errorf("%s: want a retry after an hour, %d requests", name, site.hits.Load())
		}
	}
}

func TestFailureKeepsStaleTag(t *testing.T) {
	site := &fakeSite{location: "https://github.com/x/y/releases/tag/v0.3.0", status: 302}
	srv := site.server(t)
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	c := newChecker(t, srv.URL, &now)
	c.Latest(context.Background(), false)
	now = now.Add(48 * time.Hour)
	site.status, site.location = 500, ""
	tag, err := c.Latest(context.Background(), false)
	if err == nil || tag != "v0.3.0" {
		t.Fatalf("want stale tag and an error, got %q %v", tag, err)
	}
}

func TestTimeout(t *testing.T) {
	site := &fakeSite{location: "https://github.com/x/y/releases/tag/v0.3.0", status: 302, delay: 500 * time.Millisecond}
	srv := site.server(t)
	now := time.Now()
	c := newChecker(t, srv.URL, &now)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := c.Latest(ctx, false); err == nil {
		t.Fatal("want a timeout error")
	}
	if time.Since(start) > 400*time.Millisecond {
		t.Fatalf("did not stop at the deadline: %v", time.Since(start))
	}
}

func TestCorruptCacheIsIgnored(t *testing.T) {
	now := time.Now()
	c := newChecker(t, "http://127.0.0.1:1", &now)
	os.MkdirAll(filepath.Dir(c.CacheFile), 0o755)
	os.WriteFile(c.CacheFile, []byte(`{"latest":"nonsense"`), 0o644)
	if _, ok := c.Cached(); ok {
		t.Fatal("corrupt cache accepted")
	}
	os.WriteFile(c.CacheFile, []byte(`{"checked_at":"2026-12-12T00:00:00Z","latest":"banana"}`), 0o644)
	if _, ok := c.Cached(); ok {
		t.Fatal("invalid tag accepted")
	}
}

func TestEnabled(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	cfg := filepath.Join(t.TempDir(), "config")
	if !Enabled(env(nil), cfg) {
		t.Error("default should be on")
	}
	for _, m := range []map[string]string{{"EXPLAIN_NO_UPDATE_CHECK": "1"}, {"EXPLAIN_NO_UPDATE_CHECK": "yes"}, {"CI": "true"}} {
		if Enabled(env(m), cfg) {
			t.Errorf("%v should disable", m)
		}
	}
	for _, v := range []string{"0", "false"} {
		if !Enabled(env(map[string]string{"EXPLAIN_NO_UPDATE_CHECK": v}), cfg) {
			t.Errorf("EXPLAIN_NO_UPDATE_CHECK=%s should leave it on", v)
		}
	}
	os.WriteFile(cfg, []byte("show_help_on_start = false\nupdate_check = false\n"), 0o644)
	if Enabled(env(nil), cfg) {
		t.Error("config update_check = false should disable")
	}
	os.WriteFile(cfg, []byte("update_check = true\n"), 0o644)
	if !Enabled(env(nil), cfg) {
		t.Error("update_check = true should leave it on")
	}
}

func TestWatch(t *testing.T) {
	site := &fakeSite{location: "https://github.com/x/y/releases/tag/v0.3.0", status: 302}
	srv := site.server(t)
	now := time.Now()
	c := newChecker(t, srv.URL, &now)

	w := NewWatch(c, "0.1.0")
	if _, ok := w.Result(); ok {
		t.Fatal("no result before the check ran")
	}
	if hint := w.Run(); hint != "update available: v0.3.0" {
		t.Fatalf("hint = %q", hint)
	}
	if r, ok := w.Result(); !ok || !r.Available {
		t.Fatalf("result = %+v %v", r, ok)
	}
	// Same version, and development builds: silent and no request.
	hits := site.hits.Load()
	for _, v := range []string{"0.3.0", "dev", "0.1.0-dev"} {
		w := NewWatch(c, v)
		if w.Run() != "" {
			t.Errorf("%s: want no hint", v)
		}
		if _, ok := w.Result(); ok {
			t.Errorf("%s: want no result", v)
		}
	}
	if site.hits.Load() != hits {
		t.Error("cached or dev checks must not hit the network")
	}
	// Offline: silent.
	srv.Close()
	now = now.Add(72 * time.Hour)
	c2 := newChecker(t, srv.URL, &now)
	if NewWatch(c2, "0.1.0").Run() != "" {
		t.Error("offline check should be silent")
	}
}
