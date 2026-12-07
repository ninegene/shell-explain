package examplecheck

import "strings"

// Setup snippets for the git use cases. They run before the displayed code in
// the same shell, with the identity and first branch name set through the
// environment, so the page can show plain commands.
const (
	gitEnv = "export GIT_AUTHOR_NAME=Demo GIT_AUTHOR_EMAIL=demo@example.org " +
		"GIT_COMMITTER_NAME=Demo GIT_COMMITTER_EMAIL=demo@example.org " +
		"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=init.defaultBranch GIT_CONFIG_VALUE_0=main"
	// gitRepo1 is a repository with one commit that holds a.txt.
	gitRepo1 = gitEnv + "\ngit init -q && printf 'a\\n' > a.txt && git add a.txt && git commit -qm one"
	// gitRepo2 is gitRepo1 plus a second commit.
	gitRepo2 = gitRepo1 + " && printf 'b\\n' >> a.txt && git commit -qam two"
	// gitFeature is gitRepo1 with a "feature" branch that has one more commit.
	gitFeature = gitRepo1 + " && git switch -qc feature && printf f > f.txt && git add f.txt && git commit -qm feat"
)

func init() {
	usecases := map[string]expectation{
		"mkdir my-repo\ncd my-repo\ngit init":            {setup: gitEnv, contains: []string{"Initialized empty Git repository in"}},
		"git clone https://example.org/team/project.git": {notRun: true},
		"git status": {setup: gitEnv + "\ngit init -q && printf hi > a.txt",
			contains: []string{"On branch main", "Untracked files", "a.txt"}},
		"git add a.txt\ngit commit -m \"Add a.txt\"": {setup: gitEnv + "\ngit init -q && printf hi > a.txt",
			contains: []string{"Add a.txt", "1 file changed"}},
		"git log --oneline":                        {setup: gitRepo2, contains: []string{"two", "one"}},
		"git diff":                                 {setup: gitRepo1 + " && printf 'b\\n' > a.txt", contains: []string{"-a", "+b"}},
		"git restore a.txt":                        {setup: gitRepo1 + " && printf 'b\\n' > a.txt"},
		"git restore --staged b.txt":               {setup: gitRepo1 + " && printf x > b.txt && git add b.txt"},
		"git commit --amend -m \"Better message\"": {setup: gitRepo1, contains: []string{"Better message"}},
		"git reset --soft HEAD~1":                  {setup: gitRepo2},
		"git reset --hard HEAD~1":                  {setup: gitRepo2, contains: []string{"HEAD is now at"}},
		"git revert --no-edit HEAD":                {setup: gitRepo2, contains: []string{"Revert"}},
		"git switch -c feature":                    {setup: gitRepo1, contains: []string{"Switched to a new branch 'feature'"}},
		"git switch main\ngit merge feature": {setup: gitFeature,
			contains: []string{"Switched to branch 'main'", "Fast-forward"}},
		"git switch feature\ngit rebase main": {
			setup:    gitFeature + " && git switch -q main && printf m > m.txt && git add m.txt && git commit -qm main2",
			contains: []string{"Successfully rebased"}},
		"git stash\ngit stash pop": {setup: gitRepo1 + " && printf 'b\\n' > a.txt",
			contains: []string{"Saved working directory", "Dropped"}},
		"git reflog\ngit reset --hard HEAD@{1}": {setup: gitRepo2 + " && git reset -q --hard HEAD~1",
			contains: []string{"HEAD@{0}", "HEAD is now at"}},
		"git tag v1.0\ngit tag": {setup: gitRepo1, output: "v1.0\n"},
		"git remote add origin https://example.org/team/project.git\ngit push -u origin main": {notRun: true},
		"echo \"dist/\" >> .gitignore\ngit status --short": {setup: gitRepo1 + " && mkdir dist && printf x > dist/out",
			output: "?? .gitignore\n"},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}

// The plain git examples also run after test-only setup, so the page shows
// the command alone.
func init() {
	examples := map[string]expectation{
		"git init -b main\ngit status --short": {setup: gitEnv,
			contains: []string{"Initialized empty Git repository in"}},
		"git diff --stat":                     {setup: gitRepo1 + " && printf 'b\\n' >> a.txt", contains: []string{"1 file changed"}},
		"git log --format=%s | paste -sd, -":  {setup: gitRepo2, output: "two,one\n"},
		"git rev-parse --is-inside-work-tree": {setup: gitEnv + "\ngit init -q", output: "true\n"},
		"git -c alias.st=status st --short":   {setup: gitEnv + "\ngit init -q && printf hi > a.txt", output: "?? a.txt\n"},
		"git config --local user.name Demo\ngit config --get user.name": {setup: gitEnv + "\ngit init -q",
			output: "Demo\n"},
		"git status -sb": {setup: gitEnv + "\ngit init -q && printf hi > a.txt", contains: []string{"?? a.txt"}},
	}
	for code, want := range examples {
		expected[strings.TrimSpace(code)] = want
	}
}
