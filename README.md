# go-ci

[![CI](https://github.com/Ahmedaltu/go-ci/actions/workflows/ci.yml/badge.svg)](https://github.com/Ahmedaltu/go-ci/actions/workflows/ci.yml)
[![Go version](https://img.shields.io/badge/go-1.21-blue)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A simple TCP port scanner written in Go.

## What it does

`go-ci` connects to a target host over TCP for each port in a given range and prints the ports that accepted a connection. It uses a configurable per-port dial timeout so scans complete in a predictable amount of time.

## How to run it

```sh
go build -o go-ci .
./go-ci -host example.com -start 20 -end 1024 -timeout 500ms
```

**Flags:**

| Flag | Default | Description |
|------|---------|-------------|
| `-host` | *(required)* | Target hostname or IP address |
| `-start` | *(required)* | First port in the range (1–65535) |
| `-end` | *(required)* | Last port in the range (1–65535) |
| `-timeout` | `1s` | Dial timeout per port (e.g. `500ms`, `2s`) |

Each open port is printed on its own line. The process exits with status 1 if the arguments are invalid.

## CI Pipeline

The workflow defined in `.github/workflows/ci.yml` runs on every push and pull request to any branch. It contains two jobs:

### `build`

Checks out the repository, sets up Go 1.23, and runs `go build ./...`. This confirms the module compiles cleanly with no missing imports or syntax errors. It is the first gate: there is no point running analysis tools on code that does not compile.

### `vet`

Runs `go vet ./...` to catch common correctness issues that the compiler does not flag — such as mismatched `Printf` format verbs, unreachable code, or suspicious composite literals.

**Why `vet` depends on `build`:** `vet` is declared with `needs: build`, so it only starts after `build` succeeds. This ordering matters because `go vet` itself requires the code to be compilable; if the build is broken, `vet` would fail with a confusing compilation error rather than a meaningful vet diagnostic. Gating on `build` also avoids wasting runner minutes when the root cause is obvious.
