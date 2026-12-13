package update

import (
	"path/filepath"
	"strings"
)

// Method is how this binary was installed.
type Method string

const (
	Homebrew Method = "homebrew"
	Mise     Method = "mise"
	Script   Method = "script"
	Unknown  Method = "unknown"
)

// Install is the result of looking at the executable's location.
type Install struct {
	Method Method `json:"method"`
	// Certain is false when the method is a guess from a default location.
	Certain bool `json:"certain"`
}

// Detect classifies an executable path conservatively. resolved is the path
// after symlinks (Homebrew links bin/explain into its Cellar), raw is the path
// as the process was started. home is the user's home directory and miseData
// the value of MISE_DATA_DIR, either of which may be empty.
func Detect(raw, resolved, home, miseData string) Install {
	if resolved == "" {
		resolved = raw
	}
	clean := filepath.ToSlash(filepath.Clean(resolved))
	inst := Install{Method: Unknown}
	switch {
	case strings.Contains(clean, "/Cellar/shell-explain/"):
		inst.Method, inst.Certain = Homebrew, true
	case strings.Contains(clean, "/mise/installs/") || (miseData != "" && strings.HasPrefix(clean, filepath.ToSlash(filepath.Clean(miseData))+"/installs/")):
		inst.Method, inst.Certain = Mise, true
	case home != "" && filepath.Clean(filepath.Dir(resolved)) == filepath.Join(home, ".local", "bin"):
		// The installer's default directory; a copy or --dir choice can look the same.
		inst.Method = Script
	}
	return inst
}

const (
	brewCommand   = "brew update && brew upgrade ninegene/tap/shell-explain"
	miseCommand   = "mise upgrade github:ninegene/shell-explain"
	scriptCommand = "curl -fsSL https://github.com/ninegene/shell-explain/releases/latest/download/install.sh | sh -s -- --force"
)

// Command returns the upgrade command for a method. The install script is
// re-run with --force because it refuses to replace an existing explain.
func Command(m Method) string {
	switch m {
	case Homebrew:
		return brewCommand
	case Mise:
		return miseCommand
	}
	return scriptCommand
}
