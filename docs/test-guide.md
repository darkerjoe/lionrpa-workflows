# Workflow Test Guide

Each platform is an independent Go module. Run checks in the platform directory:

```powershell
cd C:\ws-lionrpa-workflows\wechat
$env:GOWORK = "off"
go test ./... -count=1

cd C:\ws-lionrpa-workflows\xiaohongshu
$env:GOWORK = "off"
go test ./... -count=1
```

A workflow package is added only when its real implementation and tests are
ready. The current repository contains documentation scaffolding and module
roots; it does not register any platform workflow yet.
