# Go Report Card (jimschubert's fork)

[![Go Report Card](https://img.shields.io/endpoint?url=https://jimschubert.github.io/goreportcard/badge.json)](https://jimschubert.github.io/goreportcard/)

A web application and CLI that generate a report on the quality of a Go project, using checks such as `gofmt`, `go vet`, `gocyclo`, `ineffassign`, `misspell`, and license detection.

This is a personal fork of [gojp/goreportcard](https://github.com/gojp/goreportcard). The upstream project has been retired and its public site is no longer running. I maintain this fork for my own use cases, and it is not a publicly available service as upstream was.

## Why this fork exists

1. **Self-hosting only.** There is no public instance of the web app. If you want the web UI, run it yourself (see [Self-hosting the web app](#self-hosting-the-web-app)). You will pick up any changes/improvements I have made, so this _might_ be different from what you're accustomed to.
2. **A GitHub Action is the main entrypoint.** My intention is to use this project as a GitHub Action that grades a repository in CI, writes a summary of the job, and publishes a badge. This is planned and not yet implemented.
3. **Fix report card generation.** Several checks in upstream produce misleading results. For example, `go vet` always seems to report 100%, missing tools can produce a silent failing grade, and vendored code is graded. I plan to fix these issues in my fork.

## Status

* This fork is based on the upstream code. Check fixes are in progress.
* The GitHub Action is not yet built.

See [Container images](IMAGES.md) for Docker, CLI, and GitHub Action usage.

## Self-hosting the web app

Requires a Go toolchain matching the version in `go.mod`.

```
git clone https://github.com/jimschubert/goreportcard.git
cd goreportcard
make install
```

Now run:

```
make start
```

`make start` stores Badger data in `./db` by default. Set `GRC_DATABASE_PATH` to use another writable directory:

```
GRC_DATABASE_PATH=$HOME/.local/share/goreportcard make start
```

and you should see

```
Running on :8000...
```

Navigate to `localhost:8000` and you should see the Go Report Card front page.

Badge sharing links are disabled by default. Use `go run ./cmd/goreportcard -domain example.com` to enable them for an HTTPS installation at `https://example.com`.

## Command Line Interface

There is also a CLI available for grading applications on your local machine.

The active checks run `gofmt` and `go vet` from the Go toolchain and use the
versions of `gocyclo`, `ineffassign`, and the maintained `golangci/misspell`
fork pinned in `go.mod`. Run `make install` to install those tools on your
`PATH`. Checks that cannot run are reported as errors. To keep large
repositories fast, misspell is skipped above 300 Go files and ineffassign above
100; a skipped check scores 100%.

Example usage:
```
git clone https://github.com/jimschubert/goreportcard.git
cd goreportcard
make install
go install ./cmd/goreportcard-cli
goreportcard-cli
```

```
Grade .......... A+  99.9%
Files ................ 362
Issues ................. 2
gofmt ............... 100%
go_vet ............... 99%
gocyclo .............. 99%
golint .............. 100%
ineffassign ......... 100%
license ............. 100%
misspell ............ 100%
```

Verbose output:

```
goreportcard-cli -v
```

```
Grade .......... A+  99.9%
Files ................ 362
Issues ................. 2
gofmt ............... 100%
go_vet ............... 99%
go_vet  vendor/github.com/prometheus/client_golang/prometheus/desc.go:25
        error: cannot find package "github.com/prometheus/client_model/go" in any of: (vet)

gocyclo .............. 99%
gocyclo internal/download/download.go:22
        warning: cyclomatic complexity 17 of function download() is high (> 15) (gocyclo)

golint .............. 100%
ineffassign ......... 100%
license ............. 100%
misspell ............ 100%
```

The sample output above is from upstream and predates the check fixes in this fork. Actual output will differ.

## Contributing

This is a personal fork, so I may not review contributions quickly. Issues and pull requests are welcome, but there is no guarantee of a response. For general Go Report Card issues, the [upstream project](https://github.com/gojp/goreportcard/issues) is still the reference point.

## Academic Citation

If you use Go Report Card for academic purposes, please use the following citation:

```
@Misc{schaaf-smith-goreportcard,
    author = {Schaaf, Herman and Smith, Shawn},
    title  = {Go Report Card: A report card for your Go application},
    year   = {2015--},
    url    = {https://www.goreportcard.com/},
    note   = {[Online; accessed <today>]}
}
```

## License

The code is licensed under the permissive Apache v2.0 license. [Read this](https://tldrlegal.com/license/apache-license-2.0-(apache-2.0)) for a summary.
