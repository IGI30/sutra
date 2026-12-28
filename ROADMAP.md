# Roadmap

This page shows what we are working toward and where help is useful. The order can change as people use Sutra and report problems. There are no promised delivery dates.

**Status:** Sutra is in public beta. The API, SDK and database schema can still change between releases. Test recovery and capacity with your own workload before you depend on it, and read [Compatibility, rollout and rollback](docs/guides/upgrades.md) before each upgrade.

The default installation stays one Sutra server and one PostgreSQL database.

## Now: make the beta dependable

### Safe upgrades

- Rehearse upgrades from earlier schemas with open workflows. Keep replay histories and cancellation cases as regression fixtures.
- Run old and new servers side by side and write down which combinations work ([#68](https://github.com/debrajrout/sutra/issues/68)).
- Show pending migrations, log progress and list the required steps for each release ([#126](https://github.com/debrajrout/sutra/issues/126), [#125](https://github.com/debrajrout/sutra/issues/125), [#158](https://github.com/debrajrout/sutra/issues/158)).
- Exercise the Helm chart against disposable clusters, including a rolling restart, an unavailable database and secret rotation ([#28](https://github.com/debrajrout/sutra/issues/28), [#83](https://github.com/debrajrout/sutra/issues/83)).

### Correct results and recovery

- Count a usage flush once when its reply is lost ([#99](https://github.com/debrajrout/sutra/issues/99)).
- Make schedules fire when they should and report what they skipped ([#112](https://github.com/debrajrout/sutra/issues/112), [#101](https://github.com/debrajrout/sutra/issues/101), [#113](https://github.com/debrajrout/sutra/issues/113), [#114](https://github.com/debrajrout/sutra/issues/114), [#115](https://github.com/debrajrout/sutra/issues/115)).
- Deliver retried signals once across continue-as-new ([#104](https://github.com/debrajrout/sutra/issues/104)) and close timed-out children once ([#116](https://github.com/debrajrout/sutra/issues/116)).
- Show rejected workflow decisions on the run ([#107](https://github.com/debrajrout/sutra/issues/107)) and stop a wrong context from hanging a worker ([#108](https://github.com/debrajrout/sutra/issues/108)).
- Publish comparable latency, throughput and memory measurements with the hardware, workflow depth and worker configuration.
- Reconcile the 48-hour endurance run with later results ([#8](https://github.com/debrajrout/sutra/issues/8)).
- Measure database growth and recovery time for installations that keep every payload in PostgreSQL.
- Test the replay code with broken input ([#47](https://github.com/debrajrout/sutra/issues/47)) and the Prometheus alerts with real failures ([#65](https://github.com/debrajrout/sutra/issues/65)).

### Clear errors and first steps

- Say what is wrong early: an unusable server URL ([#172](https://github.com/debrajrout/sutra/issues/172)), registration mistakes ([#176](https://github.com/debrajrout/sutra/issues/176)), misspelled settings ([#124](https://github.com/debrajrout/sutra/issues/124)), and one page that explains every error ([#157](https://github.com/debrajrout/sutra/issues/157)).
- Ready-to-run examples: a nightly job ([#61](https://github.com/debrajrout/sutra/issues/61)), an AI agent that survives a restart ([#46](https://github.com/debrajrout/sutra/issues/46)), and a recipe for a slow outside job ([#23](https://github.com/debrajrout/sutra/issues/23)).
- Checked instructions for Windows PowerShell ([#82](https://github.com/debrajrout/sutra/issues/82)), Podman ([#25](https://github.com/debrajrout/sutra/issues/25)) and HTTPS ([#60](https://github.com/debrajrout/sutra/issues/60)).
- A file import that resumes after a crash ([#138](https://github.com/debrajrout/sutra/issues/138)) and a transactional outbox example ([#160](https://github.com/debrajrout/sutra/issues/160)).
- Runnable examples in the Go SDK reference ([#24](https://github.com/debrajrout/sutra/issues/24)).
- Build something small and tell us where you got stuck ([#40](https://github.com/debrajrout/sutra/issues/40)). This is the most useful feedback we can get.

## Next: needed before a stable release

### Clear support promises

- Define the supported PostgreSQL and Go version matrix ([#27](https://github.com/debrajrout/sutra/issues/27), [#44](https://github.com/debrajrout/sutra/issues/44)).
- Define the compatibility window for mixed worker versions.
- Document migration and deprecation procedures with tested rollback boundaries.

### Proven failure handling

- Test promotion of a PostgreSQL standby under load. Check for lost or stuck runs and publish the measured failover time.
- Validate backup recovery under sustained load, including external effects and long-lived timers.

### Everyday developer and operator tools

- Let tests skip long sleeps ([#36](https://github.com/debrajrout/sutra/issues/36)).
- Start, inspect and cancel workflows from the terminal ([#29](https://github.com/debrajrout/sutra/issues/29)).
- See which timers a workflow is waiting on ([#66](https://github.com/debrajrout/sutra/issues/66)) and download its history from the console ([#41](https://github.com/debrajrout/sutra/issues/41)).
- Quiet workflow logs during replay ([#136](https://github.com/debrajrout/sutra/issues/136)) and waits that can time out ([#137](https://github.com/debrajrout/sutra/issues/137)).
- Keep console pages usable while the server restarts ([#139](https://github.com/debrajrout/sutra/issues/139), [#142](https://github.com/debrajrout/sutra/issues/142)) and list pending activities across workflows ([#141](https://github.com/debrajrout/sutra/issues/141)).
- Complete the shipped alerts ([#127](https://github.com/debrajrout/sutra/issues/127), [#128](https://github.com/debrajrout/sutra/issues/128)) and the Helm options clusters expect ([#198](https://github.com/debrajrout/sutra/issues/198), [#153](https://github.com/debrajrout/sutra/issues/153), [#154](https://github.com/debrajrout/sutra/issues/154), [#155](https://github.com/debrajrout/sutra/issues/155)).
- Check the console for accessibility problems in CI ([#43](https://github.com/debrajrout/sutra/issues/43)).
- A Grafana dashboard ([#26](https://github.com/debrajrout/sutra/issues/26)), a plain download without Docker ([#64](https://github.com/debrajrout/sutra/issues/64)) and ARM images ([#63](https://github.com/debrajrout/sutra/issues/63)).

### Python SDK

Python is the next language, and TypeScript follows. Both are explained in [decision 0012](docs/decisions/0012-language-sdks.md), and [#277](https://github.com/debrajrout/sutra/issues/277) tracks the work. It stays experimental until it passes the shared tests and the crash tests. This does not hold up the reliability work above.

1. **Groundwork.** One page with every rule a worker must follow ([#252](https://github.com/debrajrout/sutra/issues/252)), shared tests for all SDKs ([#35](https://github.com/debrajrout/sutra/issues/35), [#256](https://github.com/debrajrout/sutra/issues/256)) and the package with its checks ([#253](https://github.com/debrajrout/sutra/issues/253)).
2. **Client.** Start workflows and read results from Python ([#31](https://github.com/debrajrout/sutra/issues/31)).
3. **Activities.** Run one step of a Go workflow in Python ([#33](https://github.com/debrajrout/sutra/issues/33)).
4. **Workflows.** Write the whole workflow in Python ([#266](https://github.com/debrajrout/sutra/issues/266)), then signals ([#267](https://github.com/debrajrout/sutra/issues/267)), cancel ([#268](https://github.com/debrajrout/sutra/issues/268)), child workflows ([#269](https://github.com/debrajrout/sutra/issues/269)), versions ([#270](https://github.com/debrajrout/sutra/issues/270)), warnings for unsafe code ([#271](https://github.com/debrajrout/sutra/issues/271)) and checks against old runs ([#272](https://github.com/debrajrout/sutra/issues/272)).
5. **First release.** Crash tests ([#273](https://github.com/debrajrout/sutra/issues/273)), an example ([#274](https://github.com/debrajrout/sutra/issues/274)), a getting started page ([#275](https://github.com/debrajrout/sutra/issues/275)) and a package on PyPI ([#276](https://github.com/debrajrout/sutra/issues/276)).

## Later: wanted, but the design comes first

These need a concrete use case and an agreed design. Please comment on the issue before writing code. Look for the [design first](https://github.com/debrajrout/sutra/issues?q=is%3Aissue+is%3Aopen+label%3A%22design+first%22) label.

- **More languages.** TypeScript comes after Python, starting with a client ([#32](https://github.com/debrajrout/sutra/issues/32)) and activities ([#34](https://github.com/debrajrout/sutra/issues/34)). Clients for Java ([#48](https://github.com/debrajrout/sutra/issues/48)) and Rust ([#49](https://github.com/debrajrout/sutra/issues/49)) are welcome in their own repositories. An OpenAPI description ([#30](https://github.com/debrajrout/sutra/issues/30)) helps every language. The wider discussion is in [#38](https://github.com/debrajrout/sutra/issues/38).
- **Recovering a run.** Restart a failed run from a chosen step ([#111](https://github.com/debrajrout/sutra/issues/111)).
- **Control over concurrency.** Reach configured queue limits ([#102](https://github.com/debrajrout/sutra/issues/102), [#103](https://github.com/debrajrout/sutra/issues/103)), set defaults for a family of keys ([#110](https://github.com/debrajrout/sutra/issues/110)) and let child workflows join a group ([#118](https://github.com/debrajrout/sutra/issues/118)).
- **Scheduling.** Last day of the month ([#163](https://github.com/debrajrout/sutra/issues/163)), one safe create-or-update call ([#164](https://github.com/debrajrout/sutra/issues/164)) and delayed starts ([#109](https://github.com/debrajrout/sutra/issues/109)).
- **Retention without a bucket** for installations that only run PostgreSQL ([#105](https://github.com/debrajrout/sutra/issues/105)).
- **Other object storage.** S3-compatible storage for large payloads ([#37](https://github.com/debrajrout/sutra/issues/37)). Portable adapters need a compatibility plan. A bucket stays optional.
- **Connecting other systems.** Tell another service when a workflow finishes or fails ([#50](https://github.com/debrajrout/sutra/issues/50)).
- **Scaling workers** from the amount of waiting work ([#45](https://github.com/debrajrout/sutra/issues/45)).
- **Finding workflows.** Search by the start of a tag ([#67](https://github.com/debrajrout/sutra/issues/67)) and saved console filters ([#42](https://github.com/debrajrout/sutra/issues/42)).

## Not planned

| Idea | Why not |
| --- | --- |
| Another database, or Redis as a required service | State changes, queues and search share PostgreSQL transactions. One dependency is the point of Sutra. See [decision 0001](docs/decisions/0001-postgres-only-state.md). |
| gRPC in place of the HTTP API | Plain HTTP and JSON work with any language and with `curl`. See [decision 0002](docs/decisions/0002-http-json-api.md). |
| Live query and update calls into a running workflow | A workflow publishes state with `SetState`, and callers send signals. See [Moving from Temporal](docs/guides/moving-from-temporal.md). |
| Importing open runs from another engine | Their histories record different steps. Finish old runs where they started and begin new ones on Sutra. |
| Replication across regions | Sutra runs in one cluster. Use PostgreSQL high availability and tested backups for recovery. |
| Exactly-once calls to outside services | No engine can guarantee this alone. Sutra gives each activity an [idempotency key](docs/concepts/activities.md#idempotency) to send. |

A strong use case can change a "no". Open an issue and describe the problem first.

## Take part

- Follow progress on the [project board](https://github.com/users/debrajrout/projects/4).
- New here? Look for [good first issues](https://github.com/debrajrout/sutra/contribute) and read [CONTRIBUTING.md](CONTRIBUTING.md).
- [Propose a change](https://github.com/debrajrout/sutra/issues/new/choose) · [Shipped changes](docs/CHANGELOG.md)
