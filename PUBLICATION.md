# Publication Guide

## Current Coordinates

- module: `github.com/animalab-netizen/go-ode`
- package: `ode`
- version: `0.1.0`

## Intended Publication Model

`go-ode` is designed for standard Go module consumption through public Git hosting and semantic tags.

## Release Checklist

1. Run `go test ./...`
2. Update `CHANGELOG.md`
3. Confirm examples still match the runtime vocabulary
4. Create and push tag `v0.1.0`
5. Validate consumption from `go-ode-consumer`
