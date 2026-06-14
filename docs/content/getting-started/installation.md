---
title: "Installation"
description: "Install netease163 from a release, with go install, or from source."
weight: 20
---

## Prebuilt binaries

Every [release](https://github.com/tamnd/netease163-cli-cli/releases) carries archives for Linux, macOS,
and Windows on amd64 and arm64, plus deb, rpm, and apk packages for Linux.
Download, unpack, put `netease163` on your `PATH`, done. The `checksums.txt`
on each release is signed with keyless [cosign](https://docs.sigstore.dev/) if
you want to verify before running.

## With Go

```bash
go install github.com/tamnd/netease163-cli-cli/cmd/netease163@latest
```

That puts `netease163` in `$(go env GOPATH)/bin`, which is `~/go/bin` unless
you moved it. Make sure that directory is on your `PATH`.

## From source

```bash
git clone https://github.com/tamnd/netease163-cli-cli
cd netease163-cli-cli
make build        # produces ./bin/netease163
./bin/netease163 version
```

## Container image

```bash
docker run --rm ghcr.io/tamnd/netease163:latest --help
```

## Checking the install

```bash
netease163 version
```

prints the version and exits.
