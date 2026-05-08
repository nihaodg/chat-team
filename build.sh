#!/bin/bash
cd "$(dirname "$0")"
export PATH=$PATH:$(go env GOPATH)/bin
wails build -platform windows/amd64 -clean 2>&1
