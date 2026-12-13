package update

import (
	"context"
	"sync"
)

// Watch runs one background check for the interactive browser and keeps its
// result, so the browser can show a hint while it runs and the caller can
// print the full notice after it exits, without ever waiting for the network.
type Watch struct {
	checker Checker
	current string
	timeout func() (ctx context.Context, cancel context.CancelFunc)

	mu     sync.Mutex
	result Result
	known  bool
}

// NewWatch prepares a check of current against the latest release.
func NewWatch(c Checker, current string) *Watch {
	return &Watch{checker: c, current: current, timeout: func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(context.Background(), BackgroundTimeout)
	}}
}

// Run does the check, using the cache when it is fresh, and returns the
// short hint when a newer release exists. Any failure returns "" quietly. It
// is meant to run off the UI goroutine.
func (w *Watch) Run() string {
	if IsDev(w.current) {
		return ""
	}
	ctx, cancel := w.timeout()
	defer cancel()
	latest, err := w.checker.Latest(ctx, false)
	// A failed refresh still returns the stale cached tag, which is worth showing.
	_ = err
	if latest == "" {
		return ""
	}
	r := Evaluate(w.current, latest)
	w.mu.Lock()
	w.result, w.known = r, r.Available
	w.mu.Unlock()
	if !r.Available {
		return ""
	}
	return Short(r)
}

// Result returns the finished check's result without waiting; ok is false
// unless a newer release is known.
func (w *Watch) Result() (Result, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.result, w.known
}
