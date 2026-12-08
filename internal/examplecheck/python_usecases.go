package examplecheck

import "strings"

// The python3 use cases run on the host's Python in the fixture folder. A
// test-only setup writes the small script or test file that an example reads,
// so the page shows the command alone. The interactive, shell-changing,
// network and server ones are reviewed only.
func init() {
	const (
		hello = "printf 'print(\"hello\")\\n' > hello.py"
		greet = "printf 'import sys\\nprint(\"Hello, \" + sys.argv[1])\\n' > greet.py"
		unit  = "printf 'import unittest\\nclass T(unittest.TestCase):\\n    def test_ok(self):\\n        self.assertEqual(1 + 1, 2)\\n' > test_ok.py"
	)
	usecases := map[string]expectation{
		"python3 hello.py":              {setup: hello, output: "hello\n"},
		"echo 'print(2**10)' | python3": {output: "1024\n"},
		"python3 greet.py Ada":          {setup: greet, output: "Hello, Ada\n"},
		"echo '{\"a\":1,\"b\":[1,2]}' | python3 -m json.tool": {
			output: "{\n    \"a\": 1,\n    \"b\": [\n        1,\n        2\n    ]\n}\n"},
		"python3":                                                  {notRun: true},
		"python3 -i hello.py":                                      {notRun: true},
		"python3 -m venv .venv":                                    {},
		"source .venv/bin/activate":                                {notRun: true},
		"python3 -m pip install requests":                          {notRun: true},
		"python3 -c 'import sys; print(sys.executable)'":           {contains: []string{"python"}},
		"python3 -m unittest":                                      {setup: unit, contains: []string{"OK"}},
		"python3 -m py_compile hello.py":                           {setup: hello},
		`python3 -m timeit '"-".join(str(n) for n in range(100))'`: {contains: []string{"loops"}},
		"python3 -m pydoc json":                                    {contains: []string{"Help on package json"}},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
