package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ninegene/shell-explain/content"
	"github.com/ninegene/shell-explain/internal/catalog"
	"github.com/ninegene/shell-explain/internal/detect"
	"github.com/ninegene/shell-explain/internal/update"
)

func runUpdate(t *testing.T, version, status string, inst update.Install, args ...string) (int, string, string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status == "" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Location", "https://github.com/x/y/releases/tag/"+status)
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()
	c, err := catalog.Load(content.Files)
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	cfg := Config{Version: version, Width: 40, Detector: detect.Detector{OS: "linux", Path: t.TempDir()}, Install: inst,
		Update: update.Checker{URL: srv.URL, CacheFile: filepath.Join(t.TempDir(), "c.json")}}
	code := Run(context.Background(), c, append([]string{"update-check"}, args...), &out, &errOut, cfg)
	return code, out.String(), errOut.String()
}

func TestUpdateCheckNewer(t *testing.T) {
	code, out, _ := runUpdate(t, "0.1.0", "v0.3.0", update.Install{Method: update.Homebrew, Certain: true})
	if code != 10 || !strings.Contains(out, "v0.1.0 -> v0.3.0") || !strings.Contains(out, "brew upgrade ninegene/tap/shell-explain") || strings.Contains(out, "mise upgrade") {
		t.Fatalf("code %d:\n%s", code, out)
	}
}

func TestUpdateCheckCurrentAndDev(t *testing.T) {
	if code, out, _ := runUpdate(t, "0.3.0", "v0.3.0", update.Install{}); code != 0 || !strings.Contains(out, "up to date") {
		t.Fatalf("code %d:\n%s", code, out)
	}
	if code, out, _ := runUpdate(t, "dev", "v0.3.0", update.Install{}); code != 0 || !strings.Contains(out, "development build") {
		t.Fatalf("code %d:\n%s", code, out)
	}
}

func TestUpdateCheckJSON(t *testing.T) {
	code, out, _ := runUpdate(t, "0.1.0", "v0.3.0", update.Install{Method: update.Mise, Certain: true}, "--format", "json")
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil || code != 10 {
		t.Fatalf("code %d, %v:\n%s", code, err, out)
	}
	if doc["update_available"] != true || doc["latest"] != "v0.3.0" || doc["install_method"] != "mise" || doc["upgrade_command"] != "mise upgrade github:ninegene/shell-explain" {
		t.Fatalf("%v", doc)
	}
	if !strings.Contains(out, "&&") {
		t.Fatalf("commands must not be HTML-escaped:\n%s", out)
	}
	_, out, _ = runUpdate(t, "0.1.0", "v0.3.0", update.Install{Method: update.Unknown}, "--format", "json")
	if !strings.Contains(out, `"upgrade_command": null`) {
		t.Fatalf("unknown method should have no single command:\n%s", out)
	}
}

func TestUpdateCheckFailure(t *testing.T) {
	code, out, errOut := runUpdate(t, "0.1.0", "", update.Install{})
	if code != 1 || out != "" || !strings.Contains(errOut, "could not check") {
		t.Fatalf("code %d out %q err %q", code, out, errOut)
	}
	code, out, _ = runUpdate(t, "0.1.0", "", update.Install{}, "--format", "json")
	if code != 1 || !strings.Contains(out, "check_failed") {
		t.Fatalf("code %d out %q", code, out)
	}
}

func TestUpdateCheckRejectsArguments(t *testing.T) {
	if code, _, _ := runUpdate(t, "0.1.0", "v0.3.0", update.Install{}, "extra"); code != 2 {
		t.Fatalf("code %d", code)
	}
}

func TestHelpMentionsUpdateCheck(t *testing.T) {
	if !strings.Contains(Help, "explain update-check") || !strings.Contains(Help, "EXPLAIN_NO_UPDATE_CHECK") {
		t.Fatal("help should document update-check and the opt-out")
	}
}
