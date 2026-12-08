# Architecture

## Scope

A Go starter for planning create, update, and delete actions from desired and observed resource state. It deliberately does not connect to a cluster or apply changes.

## Design

The starter keeps its domain logic in a small library package and exposes a deterministic command-line example. Inputs and validation are explicit; no external services or credentials are required.

## Production considerations

Before adapting this prototype for production, define persistence, authentication, observability, operational limits, threat model, and integration tests for the target environment.
