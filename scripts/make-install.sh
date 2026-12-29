#!/bin/sh

go install github.com/alecthomas/gometalinter
go install golang.org/x/lint/golint@v0.0.0-20241112194109-818c5a804067
go install github.com/fzipp/gocyclo/cmd/gocyclo@v0.6.0
go install github.com/gordonklaus/ineffassign@v0.2.0
go install github.com/client9/misspell/cmd/misspell@v0.3.4
go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
