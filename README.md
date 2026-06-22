# go-ode

`go-ode` is the Go expression of the ODE runtime family.

It provides a compact, native execution vocabulary for:

- direct `UseCase` delivery
- `ChainUseCase` comparison flows
- ordered `SequenceUseCase` execution
- guard-first dispatch rejection
- lightweight semantic publication channels

## Status

This repository is the Go runtime package, meant to be consumed by backend showcases such as `go-ode-consumer`.

## Coordinates

- module: `github.com/animalab-netizen/go-ode`
- package: `ode`
- version: `0.1.0`

## Public API

- `UseCase`
- `ChainUseCase`
- `SequenceUseCase`
- `UseCaseDispatcher`
- `Output`, `ValueOutput`, `ErrorOutput`, `EmptyOutput`
- `BaseViewModel`, `Channel`
- `HttpError`, `ConnectionError`, `GuardRejectedError`, `UnexpectedResponseError`

## Why ODE in Go

ODE keeps orchestration visible. Instead of spreading branching and edge-case handling across handlers and service functions, the business story stays concentrated in named use cases.

## Validation

```bash
go test ./...
```

## Additional Guides

- [PUBLICATION.md](/Users/caiosanchezchristino/Desktop/ode-projects/go-ode/PUBLICATION.md)
- [USECASE_GUIDE.md](/Users/caiosanchezchristino/Desktop/ode-projects/go-ode/USECASE_GUIDE.md)
