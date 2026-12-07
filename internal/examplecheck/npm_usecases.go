package examplecheck

import "strings"

// npmProject is a test-only setup: a project folder with a package.json.
const npmProject = "npm init -y > /dev/null 2>&1"

// The npm use cases that start a project or run a script work offline in a
// fixture project and run in the tests; the ones that download from the
// registry are reviewed only.
func init() {
	usecases := map[string]expectation{
		"npm init -y": {contains: []string{`"version": "1.0.0"`}},
		"npm run build": {setup: npmProject + "\nnpm pkg set scripts.build='echo building' > /dev/null 2>&1",
			contains: []string{"building"}},
		"npm test": {setup: npmProject + "\nnpm pkg set scripts.test='echo tests-ok' > /dev/null 2>&1",
			contains: []string{"tests-ok"}},
		"npm run": {setup: npmProject + "\nnpm pkg set scripts.hi='echo hi' > /dev/null 2>&1",
			contains: []string{"hi", "echo hi"}},
		"npm pkg set scripts.hi=\"echo hi\"": {setup: npmProject},
		"npm install express":                {notRun: true},
		"npm install --save-dev eslint":      {notRun: true},
		"npm install":                        {notRun: true},
		"npm uninstall express":              {notRun: true},
		"npm outdated":                       {notRun: true},
		"npm update":                         {notRun: true},
		"npm audit":                          {notRun: true},
		"npx cowsay hello":                   {notRun: true},
		"npm view express version":           {notRun: true},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
