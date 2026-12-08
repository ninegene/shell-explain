package examplecheck

import "strings"

// The go use cases run on the host's Go in the fixture folder, which has no
// network. A test-only setup writes the small module that an example reads, so
// the page shows the command alone. The ones that download code are reviewed
// only.
func init() {
	const (
		mod   = "go mod init demo > /dev/null 2>&1"
		hi    = `printf 'package main\nimport "fmt"\nfunc main(){fmt.Println("hi")}\n' > main.go`
		empty = `printf 'package main\nfunc main(){}\n' > main.go`
		// unit is a package with one function and one passing test.
		unit = `printf 'package demo\nfunc Add(a, b int) int { return a + b }\n' > add.go` + "\n" +
			`printf 'package demo\nimport "testing"\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal("bad")\n\t}\n}\n' > add_test.go`
	)
	usecases := map[string]expectation{
		"go run main.go":                  {setup: hi, output: "hi\n"},
		"go mod init example.org/hello":   {contains: []string{"creating new go.mod"}},
		"go build -o hello .\n./hello":    {setup: hi + "\n" + mod, output: "hi\n"},
		"go test ./...":                   {setup: mod + "\n" + unit, contains: []string{"ok", "demo"}},
		"go test -v -run TestAdd ./...":   {setup: mod + "\n" + unit, contains: []string{"TestAdd", "PASS"}},
		"go vet ./...":                    {setup: empty + "\n" + mod},
		"go fmt ./...":                    {setup: `printf 'package main\nfunc main(){  }\n' > main.go` + "\n" + mod, output: "main.go\n"},
		"go get example.org/greet@v1.2.0": {notRun: true},
		"go mod tidy":                     {setup: empty + "\n" + mod},
		"go list -m all":                  {setup: mod, output: "demo\n"},
		"go list ./...":                   {setup: empty + "\n" + mod, output: "demo\n"},
		"GOOS=linux GOARCH=amd64 go build -o hello-linux .": {setup: empty + "\n" + mod},
		"go doc strings.ToUpper":                            {contains: []string{"func ToUpper"}},
		"go install example.org/tool@latest":                {notRun: true},
	}
	for code, want := range usecases {
		expected[strings.TrimSpace(code)] = want
	}
}
