---
schema_version: 1
id: go
title: go
summary: Build, run, test and manage Go programs.
aliases: []
tags: [developer, go, build]
implementations: [upstream]
updated: 2026-12-08
popularity: 2
references:
  - https://pkg.go.dev/cmd/go
  - https://go.dev/doc/
---
## Common
### Overview
`go` is the one command for Go work: it compiles programs (`go build`), runs them (`go run`), tests them (`go test`), checks them (`go vet`) and manages the modules that a project depends on (`go mod`). A Go project is a folder with a `go.mod` file that names the module and its dependencies.

### Background
`go` is the command of the Go toolchain, and its manual is on pkg.go.dev. The examples work in a temporary folder with no network. The tool tested here is Go 1.27.4.

### Use case: How do I run a Go program?
`go run` compiles the file and runs it in one step. The program is built in a temporary place, so no binary is left behind.

```sh
go run main.go
```

### Use case: How do I start a new Go module?
Run it in an empty folder. `go mod init` writes a `go.mod` file that names the module; use the address where the code will live, or any name for a local program.

```sh
go mod init example.org/hello
```

### Use case: How do I build a program into a file and run it?
`go build -o hello .` compiles the package in the current folder to a file named `hello`, which you can then run without Go.

```sh
go build -o hello .
./hello
```

### Use case: How do I run all the tests of my project?
`go test` compiles and runs the tests of each package; `./...` means the current folder and every folder below it.

```sh
go test ./...
```

### Use case: How do I run one test and see its name?
`-run` takes a pattern for the test names to run, and `-v` prints each test as it runs.

```sh
go test -v -run TestAdd ./...
```

### Use case: How do I check my code for suspicious constructs?
`go vet` reports code that compiles but is probably wrong, such as a bad format string. It prints nothing when it finds nothing.

```sh
go vet ./...
```

### Use case: How do I format my code?
`go fmt` rewrites the files in the standard Go style and prints the name of each file it changed.

```sh
go fmt ./...
```

### Use case: How do I add a dependency?
`go get` downloads the module and records its version in `go.mod`. Replace the example address with the module you need. Reviewed only, because it needs the network.

Warning: a module is code that you will build and run, so add only modules you trust.

```sh
go get example.org/greet@v1.2.0
```

### Use case: How do I add missing dependencies and drop unused ones?
`go mod tidy` reads the imports of your code and makes `go.mod` match them, so run it after you add or remove an import.

```sh
go mod tidy
```

### Use case: How do I see which modules my project uses?
`-m all` lists your own module first, then every module it depends on, directly or not.

```sh
go list -m all
```

### Use case: How do I list the packages of my project?
`go list ./...` prints the import path of each package in the current folder and below.

```sh
go list ./...
```

### Use case: How do I build for another operating system?
`GOOS` and `GOARCH` choose the system and the processor, so you can build a Linux program on a Mac without extra tools, as long as the program has no C code.

```sh
GOOS=linux GOARCH=amd64 go build -o hello-linux .
```

### Use case: How do I read the documentation of a function?
`go doc` prints the documentation of a package, type or function from the installed source, without a browser.

```sh
go doc strings.ToUpper
```

### Use case: How do I install a program written in Go?
`go install` builds the program at that address and puts it in your Go `bin` folder, which should be on your `PATH`. Replace the example address with the tool you want. Reviewed only, because it needs the network.

Warning: this downloads and builds code from the network, so install only programs you trust.

```sh
go install example.org/tool@latest
```

### Examples
Print the installed version; reviewed only, because the output changes with each release:

```sh
go version
```

### Subcommands
`go build` compiles the package. `go run` compiles and runs a program. `go test` runs the tests. `go vet` reports suspicious code. `go mod` manages modules, as in `go mod init` and `go mod tidy`.

### Common mistakes
The first line of a program must be `package main` and it needs a `main` function, or `go run` says it cannot run a package. Run `go` commands in the folder that holds `go.mod`, or tell it with `-C`. Downloading modules needs the network, and the files go to a cache shared by all your projects. `go run` builds to a temporary place each time, so use `go build` for a program you run often. A newer `go` may download a different toolchain, as the `toolchain` line of `go.mod` asks.

### Portability
The commands are the same on every system; new language features come with new versions. The use cases that build, run, test and inspect code were executed on Go 1.27.4, in a temporary folder with a small module that the tests write first; the version example and the use cases that download modules are reviewed only. The Common examples were executed on Go 1.27.4 (see the development guide for the exact check).

## Upstream
### About upstream go
This is the upstream `go` tool. It is one program everywhere; what differs is the version.
