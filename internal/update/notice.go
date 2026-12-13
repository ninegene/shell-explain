package update

import (
	"fmt"
	"strings"
)

// Short is the one-line hint shown inside the terminal UI.
func Short(r Result) string {
	return "update available: " + tag(r.Latest)
}

func tag(s string) string {
	if v, ok := ParseVersion(s); ok {
		return v.String()
	}
	return s
}

// Notice is the text printed after the terminal UI closes, and by
// `explain update-check`, when a newer release exists. It names the one
// command that matches how this binary was installed, says so when that is a
// guess, and always ends with the website page.
func Notice(r Result, inst Install) string {
	var b strings.Builder
	fmt.Fprintf(&b, "A new explain release is available: %s -> %s\n", tag(r.Current), tag(r.Latest))
	switch {
	case inst.Method == Homebrew:
		b.WriteString("Upgrade (Homebrew):\n")
		fmt.Fprintf(&b, "  %s\n", Command(Homebrew))
		b.WriteString("  The Homebrew formula can lag a release until its update PR is merged. If brew reports\n")
		b.WriteString("  nothing to upgrade, try again later or use the install script below.\n")
	case inst.Method == Mise:
		b.WriteString("Upgrade (mise):\n")
		fmt.Fprintf(&b, "  %s\n", Command(Mise))
		b.WriteString("  If you pinned an exact version, run: mise use -g github:ninegene/shell-explain@latest\n")
	case inst.Method == Script:
		b.WriteString("Upgrade (looks like the install script, a guess from the install directory; this re-runs it):\n")
		fmt.Fprintf(&b, "  %s\n", Command(Script))
		b.WriteString("  The script checks the download's SHA-256 against the release's checksums.txt.\n")
	default:
		b.WriteString("Upgrade with the way you installed it (could not tell which that was):\n")
		fmt.Fprintf(&b, "  Homebrew:       %s\n", brewCommand)
		fmt.Fprintf(&b, "  mise:           %s\n", miseCommand)
		fmt.Fprintf(&b, "  install script: %s\n", scriptCommand)
		b.WriteString("  The script checks the download's SHA-256 and replaces explain in its default\n")
		b.WriteString("  directory, ~/.local/bin; add --dir DIR if you installed it elsewhere.\n")
	}
	fmt.Fprintf(&b, "More: %s\n", PageURL)
	return b.String()
}
