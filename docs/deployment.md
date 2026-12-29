# Deployment Guide

## Current milestone

This repository contains platform Go modules and documentation scaffolding. It
does not yet contain runnable platform workflows, a service, or a database. No
production deployment is claimed.

## Development/test requirements

- Go 1.26.0 or newer within the 1.26 line
- No external services or secrets for the current module checks

```powershell
cd C:\ws-lionrpa-workflows\wechat
$env:GOWORK = "off"
go build ./...
go test ./... -count=1

cd C:\ws-lionrpa-workflows\xiaohongshu
$env:GOWORK = "off"
go build ./...
go test ./... -count=1
```

## Future workflow releases

When workflow packages are implemented:

- tag per platform module in a way compatible with the module path;
- add per-module CI for gofmt/vet/test/race/static security;
- declare compatibility with the core `lionrpa` version and Go minimum;
- input schemas, fixtures and tests are committed with the workflow;
- no credentials, cookies, QR codes, verification codes or Profiles in the
  repository;
- workflow packages remain independently versioned by platform module.

Deployment of workflow code means building/importing the module into a RPA
runtime or agent; the RPA core owns execution, task state and audit.
