package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/ninegene/shell-explain/internal/catalog"
	"github.com/ninegene/shell-explain/internal/update"
)

// Exit statuses of `explain update-check`, besides 2 for a usage error.
const (
	exitUpToDate        = 0
	exitCheckFailed     = 1
	exitUpdateAvailable = 10
)

// runUpdateCheck looks up the latest release (always over the network, then
// refreshes the cache) and says how to upgrade. It never installs anything.
// It runs only when asked, so the opt-out for the automatic check does not apply.
func runUpdateCheck(ctx context.Context, op options, out, errOut io.Writer, cfg Config) int {
	if op.implementation != "" || op.platform != "" || op.option != "" || op.details || op.noProbe || op.section != "" || op.limitSet {
		return failure(out, errOut, op.format, fmt.Errorf("selection flags apply to command lookup only"))
	}
	if len(op.args) != 1 {
		return failure(out, errOut, op.format, fmt.Errorf("update-check takes no arguments"))
	}
	ctx, cancel := context.WithTimeout(ctx, update.ExplicitTimeout)
	defer cancel()
	latest, err := cfg.Update.Latest(ctx, true)
	if err != nil {
		if op.format == "json" {
			_ = encode(out, map[string]any{"schema_version": catalog.SchemaVersion, "error": map[string]string{"code": "check_failed", "message": err.Error()}})
		} else {
			fmt.Fprintf(errOut, "explain: could not check for a newer release: %v\nSee %s\n", err, update.PageURL)
		}
		return exitCheckFailed
	}
	r := update.Evaluate(cfg.Version, latest)
	status := exitUpToDate
	if r.Available {
		status = exitUpdateAvailable
	}
	if op.format == "json" {
		doc := map[string]any{
			"schema_version":         catalog.SchemaVersion,
			"current":                r.Current,
			"latest":                 r.Latest,
			"update_available":       r.Available,
			"development_build":      r.Dev,
			"install_method":         cfg.Install.Method,
			"install_method_certain": cfg.Install.Certain,
			"upgrade_command":        nil,
			"upgrade_commands": map[string]string{
				"homebrew": update.Command(update.Homebrew),
				"mise":     update.Command(update.Mise),
				"script":   update.Command(update.Script),
			},
			"url": update.PageURL,
		}
		if r.Available && cfg.Install.Method != update.Unknown {
			doc["upgrade_command"] = update.Command(cfg.Install.Method)
		}
		// Not encode(): the commands contain "&&", which must stay readable.
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if enc.Encode(doc) != nil {
			return exitCheckFailed
		}
		return status
	}
	switch {
	case r.Available:
		fmt.Fprint(out, update.Notice(r, cfg.Install))
	case r.Dev:
		fmt.Fprintf(out, "This is a development build (%s), so it is never told to upgrade. The latest release is %s.\nMore: %s\n", r.Current, r.Latest, update.PageURL)
	default:
		fmt.Fprintf(out, "explain %s is up to date (latest release %s).\n", r.Current, r.Latest)
	}
	return status
}
