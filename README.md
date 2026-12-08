# eco-kubernetes-operator-factory

A deterministic, dry-run planner for Kubernetes-style reconciliation.

## What this project does

A Go starter for planning create, update, and delete actions from desired and observed resource state. It deliberately does not connect to a cluster or apply changes.

## What you will find

- A small, typed domain library implementing the core behavior.
- A runnable command-line example with no external service dependency.
- Focused tests for the supported behavior and important invalid inputs.
- CI checks and short design/development notes.

## Requirements

- Go 1.25 or newer.

## Run the example

```powershell
go run ./cmd/demo
```

## Validate changes

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Boundaries

This repository is a working starter, not a production-ready platform. The README and [architecture notes](docs/architecture.md) describe what is intentionally out of scope. No license is granted by this repository unless one is added separately.

## Documentation

- [Architecture](docs/architecture.md)
- [Development](docs/development.md)
