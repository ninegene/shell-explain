package update

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const (
	// LatestURL redirects to the newest stable release's tag page. The installer
	// reads the same redirect, and it is not subject to the API's rate limit.
	LatestURL = "https://github.com/ninegene/shell-explain/releases/latest"
	// PageURL is the website's upgrade instructions.
	PageURL = "https://shell-explain.ninegene.com/cli/#upgrade"

	// CheckInterval is how long a successful check is reused.
	CheckInterval = 24 * time.Hour
	// RetryInterval is how long to wait after a failed check (offline, rate limit).
	RetryInterval = time.Hour
	// BackgroundTimeout bounds the check started by the interactive browser.
	BackgroundTimeout = 3 * time.Second
	// ExplicitTimeout bounds `explain update-check`.
	ExplicitTimeout = 8 * time.Second
)

// ErrSkipped means no request was made because the last attempt was recent.
var ErrSkipped = errors.New("update check skipped: tried recently")

// Checker looks up the latest release, reusing a small cache file. The zero
// value is not usable; fill URL and CacheFile, or use NewChecker.
type Checker struct {
	// URL is the "latest release" redirect to read.
	URL string
	// CacheFile stores the last result; empty disables caching.
	CacheFile string
	// Client performs the request; nil uses a client that does not follow redirects.
	Client *http.Client
	// Now returns the current time; nil uses time.Now.
	Now func() time.Time
}

// NewChecker returns a Checker for the public repository that caches under
// the user's cache directory (explain/update-check.json).
func NewChecker(getenv func(string) string) Checker {
	c := Checker{URL: LatestURL}
	if u := getenv("EXPLAIN_UPDATE_URL"); u != "" {
		c.URL = u
	}
	if dir, err := os.UserCacheDir(); err == nil {
		c.CacheFile = filepath.Join(dir, "explain", "update-check.json")
	}
	return c
}

type cache struct {
	CheckedAt time.Time `json:"checked_at"`
	Latest    string    `json:"latest"`
	FailedAt  time.Time `json:"failed_at,omitzero"`
}

func (c Checker) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c Checker) read() cache {
	var s cache
	if c.CacheFile == "" {
		return s
	}
	data, err := os.ReadFile(c.CacheFile)
	if err != nil || json.Unmarshal(data, &s) != nil {
		return cache{}
	}
	if _, ok := ParseVersion(s.Latest); !ok {
		s.Latest = ""
	}
	return s
}

func (c Checker) write(s cache) {
	if c.CacheFile == "" {
		return
	}
	data, err := json.Marshal(s)
	if err != nil || os.MkdirAll(filepath.Dir(c.CacheFile), 0o755) != nil {
		return
	}
	tmp := c.CacheFile + ".tmp"
	if os.WriteFile(tmp, append(data, '\n'), 0o644) != nil {
		return
	}
	if os.Rename(tmp, c.CacheFile) != nil {
		os.Remove(tmp)
	}
}

// Cached returns the latest tag stored by an earlier check, however old, and
// never touches the network.
func (c Checker) Cached() (string, bool) {
	s := c.read()
	return s.Latest, s.Latest != ""
}

// Latest returns the newest stable release tag. Unless force is set it reuses
// a check made within CheckInterval, and it does not retry within
// RetryInterval of a failure (ErrSkipped; the stale cached tag is still returned).
func (c Checker) Latest(ctx context.Context, force bool) (string, error) {
	s, now := c.read(), c.now()
	if !force {
		if s.Latest != "" && now.Sub(s.CheckedAt) < CheckInterval && !now.Before(s.CheckedAt) {
			return s.Latest, nil
		}
		if !s.FailedAt.IsZero() && now.Sub(s.FailedAt) < RetryInterval && !now.Before(s.FailedAt) {
			return s.Latest, ErrSkipped
		}
	}
	tag, err := c.fetch(ctx)
	if err != nil {
		s.FailedAt = now
		c.write(s)
		return s.Latest, err
	}
	c.write(cache{CheckedAt: now, Latest: tag})
	return tag, nil
}

// fetch reads the redirect target of the latest-release URL. It sends no
// identifiers: no cookies, no body, a generic User-Agent.
func (c Checker) fetch(ctx context.Context) (string, error) {
	client := c.Client
	if client == nil {
		client = &http.Client{}
	}
	cl := *client
	cl.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "explain-update-check")
	resp, err := cl.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 300 || resp.StatusCode > 399 {
		return "", errors.New("unexpected response: " + resp.Status)
	}
	return tagFromLocation(resp.Header.Get("Location"))
}

// tagFromLocation extracts the release tag from a ".../releases/tag/vX.Y.Z" URL
// and accepts only a stable release.
func tagFromLocation(loc string) (string, error) {
	u, err := url.Parse(loc)
	if err != nil {
		return "", errors.New("malformed redirect")
	}
	dir, tag := path.Split(u.Path)
	if !strings.HasSuffix(dir, "/releases/tag/") {
		return "", errors.New("unexpected redirect target")
	}
	v, ok := ParseVersion(tag)
	if !ok || !strings.HasPrefix(tag, "v") || !v.Release() {
		return "", errors.New("redirect is not a stable release tag")
	}
	return v.String(), nil
}
