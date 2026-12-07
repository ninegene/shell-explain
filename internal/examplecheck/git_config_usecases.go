package examplecheck

import "strings"

// The git config use cases run in the tests with HOME set to the test folder,
// so --global writes to a throw-away ~/.gitconfig and never to a real one.
func init() {
	const (
		repo     = gitEnv + "\ngit init -q"
		withName = gitEnv + "\ngit config --global user.name Demo"
		withBoth = withName + " && git config --global user.email demo@example.org"
	)
	usecases := map[string]expectation{
		"git config --global user.name \"Your Name\"\ngit config --global user.email \"you@example.org\"": {setup: gitEnv},
		"git config user.name":                               {setup: withName, output: "Demo\n"},
		"git config --list --show-origin":                    {setup: withName, contains: []string{"user.name=Demo", ".gitconfig"}},
		"git config --local user.email \"work@example.org\"": {setup: repo},
		"git config --global alias.st status\ngit st":        {setup: repo, contains: []string{"On branch main"}},
		"git config --global init.defaultBranch main":        {setup: gitEnv},
		"git config --global pull.rebase true":               {setup: gitEnv},
		"git config --global core.editor nano":               {setup: gitEnv},
		"git config --global --unset user.email":             {setup: withBoth},
		"git config --global --edit":                         {notRun: true},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
