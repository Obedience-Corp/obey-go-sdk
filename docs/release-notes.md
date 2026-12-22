# Obey Go SDK v0.4.1

```sh
go get github.com/Obedience-Corp/obey-go-sdk@v0.4.1
```

- `RunPrompt` and `StreamPrompt` now fill `Result.PoolMember` and `Result.Node`
  for a run that names no camp. This needs Obey 0.15.2 or later; with an older
  Obey both stay empty, as before.

No API changes.

Verified live on macOS arm64 against Obey 0.15.2 with an isolated daemon: without a
camp, a run on a one-member local pool reported the member and machine, and a plain
Ollama run reported only the machine. Paired machines were not run live.

---

# Obey Go SDK v0.4.0

Pool status, paired machines, usage rollups and a minimum context window for
sessions, for Obey 0.15.0.

```sh
go get github.com/Obedience-Corp/obey-go-sdk@v0.4.0
```

- `Pools` reads pool status: each member's health, free slots and context window.
  An empty name reads every pool.
- `Machines` lists paired machines and `MachineStatus` reports their reachability
  and node reports. Pairing fingerprints and credential IDs stay in `Raw` only.
- `UsageRollup` sums attempts, tokens and cost over a time window, grouped by
  model, provider, machine, pool member or agent.
- `SessionOptions.MinContext` sets the smallest context window, in tokens, a
  session needs. A pool session is placed only on members whose context holds it.
  It applies to `RunPrompt`, `StreamPrompt` and `CreateSession`.
- `Result.PoolMember` and `Result.Node`, also on the completion event, name the
  pool member and machine that served a turn. Both are empty when Obey does not
  report them, as with Obey 0.14.0 and hosted providers. `Turn.Wait` reports
  them for any turn that ran on a pool. `RunPrompt` and
  `StreamPrompt` report them only when the run names a camp
  (`SessionOptions.Camp` or `WithCamp`). Without one, the run uses Obey's
  final-only output, which does not carry them.

The new reads and `MinContext` need Obey 0.15.0 or later. Against an older Obey
they return `unsupported_protocol` before running a command. Go 1.24+, Apache-2.0
and standard-library-only runtime dependencies are unchanged.

See the [pools example](../examples/pools/main.go) and
[compatibility](compatibility.md).

---

# Obey Go SDK v0.3.1

```sh
go get github.com/Obedience-Corp/obey-go-sdk@v0.3.1
```

- `ProviderInfo.OnDevice` reports whether what a provider is sent stays on this
  machine: a local runtime or OpenAI-compatible server on a loopback address,
  or Apple's on-device model. Obey decides it from the profile's endpoint,
  which provider discovery does not expose. It is nil from an Obey that
  predates it; treat nil as not on device.

Discovery protocols, Go 1.24+, Apache-2.0 and standard-library-only runtime
dependencies are unchanged.

---

# Obey Go SDK v0.3.0

Persistent sessions verified against Obey 0.12.0, and session timers.

```sh
go get github.com/Obedience-Corp/obey-go-sdk@v0.3.0
```

- `CreateSession`, durable `Send`/`Wait`, attach/observation and session controls
  are verified against the public Obey 0.12.0 release, which advertises their
  machine protocols.
- Session timers: `SessionOptions.TimerOwner` shares a camp's timers across the
  sessions a client creates with the same owner, so replacing a session keeps them.
  A due reminder arrives on Attach as `EventTimerFired` with `Event.TimerFired`.
  `Session.Timers` lists pending timers and `Session.CancelTimer` cancels one.
- `SessionOptions.TimerPromptsToClient` hands a timer's prompt to the client as
  `TimerFired.Prompt` instead of the daemon running it, for clients that keep
  their own conversation.

Timers need an Obey that advertises the `session_timers` protocol (version 2 for
`TimerPromptsToClient`); Obey 0.12.0 does not, so against it these options return
`unsupported_protocol` before creating anything. Go 1.24+, Apache-2.0 and
standard-library-only runtime dependencies are unchanged.

See [session lifecycle](lifecycle.md) and [compatibility](compatibility.md).

---

# Obey Go SDK v0.2.0

Typed provider/model discovery and selected-route preflight for Obey 0.5.0+.

```sh
go get github.com/Obedience-Corp/obey-go-sdk@v0.2.0
```

- `Providers` reads daemon-owned route metadata without contacting providers.
- `Models` and `RefreshModels` return raw IDs, freshness and nullable capabilities.
- `Preflight` reports selected-route and execution-requirement evidence without
  creating a session or invoking inference.
- Read-only capability negotiation refuses older CLIs before provider operations.
  Discovery preserves caller cancellation, deadlines, socket routing and typed errors.
- Independent snapshots prevent callers from sharing mutable catalog state.

Go 1.24+, Apache-2.0 and standard-library-only runtime dependencies are unchanged.
Existing prompt APIs retain run-v1 compatibility with Obey 0.4.0 and earlier.
Obey 0.5.0 remains final-only and does not enforce tools-off. Persistent SDK APIs
still require additional advertised protocols. Preflight does not validate a
camp/workdir and refuses requested scope checks it cannot perform.

See [optional provider integration](provider-integration.md),
[compatibility](compatibility.md) and [integration evidence](integration-evidence.md)
for supported behavior and verification limits.

---

# Obey Go SDK v0.1.0

The first versioned Go SDK for applications using the proprietary Obey daemon.
Requires Go 1.24+, an installed Obey CLI and an operator-managed daemon.

```sh
go get github.com/Obedience-Corp/obey-go-sdk@v0.1.0
```

- Submit prompts with `RunPrompt` and `StreamPrompt`, using contexts, stdin input,
  typed results/errors and bounded subprocess output and cleanup.
- Discover machine capabilities before selecting a protocol. Preserve legacy v1
  compatibility and refuse unavailable features before mutation.
- Keep standard-library-only runtime dependencies and the Apache-2.0 license.
  Neither private Obey code, protobuf modules nor provider SDKs are dependencies.

## Released compatibility

Public Festival 0.3.26 installs Obey 0.3.0 from the verified official marketplace.
Installed-daemon integration verifies exact prompt output, one persisted turn,
stopped owned-session cleanup, safe capability refusal and offline failure without
daemon startup. Obey 0.2.5 was also verified through the v1 path.

**Obey 0.3.0 advertises only `obey.session.run` v1.** Prompt streaming therefore has
final-result fidelity. Persistent session/turn, observation, approval and control
SDK methods require additional advertised machine protocols and currently return
`unsupported_protocol` before mutation. The SDK does not start the daemon or retry
mutations automatically. Applications own their persistence, retries and approvals.

Linux amd64/arm64 use actual installed CLI/daemon integration. Native macOS arm64
SDK process lifecycle is verified in an isolated runner; it does not certify the
native daemon or every provider. Windows SDK runtime remains unsupported.

See [compatibility](compatibility.md), [lifecycle](lifecycle.md) and
[integration evidence](integration-evidence.md) for exact scope. Provider fixtures
prove orchestration and persisted state, not model quality or external tool effects.

## Distribution

The SDK is open source under [Apache-2.0](../LICENSE). The daemon is distributed
separately under its own terms. The canonical module is
`github.com/Obedience-Corp/obey-go-sdk`; import its `pkg/obey` package.
Releases use immutable Git tags. The publication workflow verifies an independent
consumer through the public Go proxy and checksum database, including license
retention and the absence of source replacements or private dependencies.
