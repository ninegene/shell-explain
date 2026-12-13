package update

import (
	"os"
	"strings"
)

// ConfigKey is the preferences-file setting that turns the automatic check off
// ("update_check = false").
const ConfigKey = "update_check"

// Enabled reports whether the interactive browser may check for a newer
// release by itself. It is off when EXPLAIN_NO_UPDATE_CHECK is set (to
// anything but 0 or false), when CI is set, or when the preferences file says
// "update_check = false". The explicit `explain update-check` command ignores it.
func Enabled(getenv func(string) string, configPath string) bool {
	if v := strings.ToLower(strings.TrimSpace(getenv("EXPLAIN_NO_UPDATE_CHECK"))); v != "" && v != "0" && v != "false" {
		return false
	}
	if getenv("CI") != "" {
		return false
	}
	if configPath != "" {
		if data, err := os.ReadFile(configPath); err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
				if ok && strings.TrimSpace(k) == ConfigKey && strings.ToLower(strings.TrimSpace(v)) == "false" {
					return false
				}
			}
		}
	}
	return true
}
