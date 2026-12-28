# 0012: Language SDKs: Python first, one shared set of tests

**Status:** accepted · 2026-12-28

## Context

Workflows and workers can only be written in Go today. The server speaks plain HTTP and JSON ([decision 0002](0002-http-json-api.md)), so other languages are possible, but the rules a worker must follow after a crash are spread over several pages and the Go code. Two SDKs that read those rules differently would leave workflows stuck.

A throwaway Python worker was tested against the beta.5 server. It ran one step of a Go workflow and a whole Python workflow with parallel steps, a signal and a timer. Both finished after the worker was killed. No server change was needed.

## Decision

- **Python comes first, TypeScript second.** TypeScript workflows start after Python workflows pass the shared tests.
- **Three stages, each useful alone:** a client, then activities, then full workflows.
- **One written protocol and one set of shared tests.** The Go SDK must pass the same tests as every other SDK.
- **Official SDKs live in this repository**, under `sdks/python` and later `sdks/typescript`. The Go SDK stays in `sdk/`, so its import path does not change.
- **Each SDK is written in its own language.** Python workflows use normal `async` code on an event loop that replays in a fixed order.
- **Python 3.11 or newer.** The package is `sutra-workflow`, imported as `sutra_workflow`.
- **Give each language its own queues.** A worker fails a task whose workflow or activity it does not know, so Go and Python workers must not share a queue.
- **An SDK is experimental** until it passes every shared test and the crash tests in CI. The docs must say so.

## Alternatives rejected

- **TypeScript first.** Also a good fit. More of our contributors have several Python projects, and many useful steps, such as running a machine learning model, need Python libraries.
- **One shared core in Rust or Go, wrapped by each language.** The rules would live in one place, but every package would need native builds for each platform, and fewer people could contribute.
- **A separate repository for each SDK.** A protocol change could then not be tested against every SDK in one pull request.
- **All languages at once.** Each needs review, releases and support. One finished SDK is worth more than four partial ones.

## Consequences

- A protocol change must update the protocol page, the shared tests and every official SDK.
- Community clients in other languages are still welcome in their own repositories.
- Python releases have their own version and say which server versions they were tested with.

## See also

- [Roadmap](../../ROADMAP.md)
- [HTTP API](../reference/http-api.md)
- [Decision 0003: step journal with replay](0003-step-journal-replay.md)
- [Replay testing](../guides/replay-testing.md)
