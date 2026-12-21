# Integration evidence

## Obey 0.5.0 discovery verification

Clean SDK candidate `1459b893d7e8a252e90159e4692ea2e913c498e7` passed the public
installed-release check on Linux arm64. Released Festival installed verified
stable Obey 0.5.0, source `950e031594b4374730e2e4fe0131b2388673d18a`, from signed
marketplace commit `35114030e6941e7d71125c39e25429574fd1176b`. Executable SHA-256:
`71060d71044bb1b7f3a70a0958d16d2cf6feae886ca3e025008b4d6d91becdce`.

The independent Go1.24 consumer retained Apache LICENSE and exactly app+SDK
modules. It verified metadata inventory without endpoint requests, selected-model
IDs with unknown capabilities, one fetch for explicit refresh, structured
readiness and unsupported tools-off/live requirements, with no discovery sessions
or inference. The actual daemon then returned the exact fixture answer once,
persisted one turn and stopped the owned session. Persistent/live execution
refused safely; offline discovery returned `daemon_unavailable` without startup.
This proves orchestration against the public daemon with a loopback provider,
not external model quality, microphone acceptance or tools-off enforcement.

## Public installed-release check

`just test installed` builds the candidate SDK into a clean independent Go 1.24
consumer using a local module archive. The module graph must contain exactly the
application and public SDK, with no `replace` directive, private Obey source,
protos or provider SDK. The downloaded module must retain the Apache-2.0 LICENSE.
The candidate archive tests the current source; it is not a published SDK version.

Released Festival installs stable Obey from its verified official marketplace in
a disposable, non-root Docker container. The test records installer receipts,
marketplace verification, versions, source provenance and executable hashes in
`.test-output/installed/`. Runtime sockets and databases stay inside the container.
The only provider is an in-process OpenAI-compatible loopback fixture with a dummy
key. No external model credentials or private checkout are required.

With Obey 0.5.0+, assertions also cover metadata-only provider inventory with
zero endpoint requests, selected model IDs and unknown capability preservation,
exactly one fetch for an explicit refresh, structured preflight, and tools-off/live
requirements reported unsupported. Discovery must leave the session set empty and
inference count zero. After daemon shutdown, provider discovery must return typed
`daemon_unavailable` without auto-start.

Assertions cover the exact prompt response, negotiated protocol, exact session and
camp identity, one provider request, and an independent CLI readback of one turn
with the session stopped. When persistent creation is advertised, the test also
checks Send/Wait, same-key deduplication, State and explicit Stop. Otherwise it
requires a typed `unsupported_protocol` refusal with identical before/after session
sets and no additional provider request. It then stops its own daemon and checks
typed failure without automatic daemon startup or another provider request.

Public Obey 0.12.0, installed by released Festival, advertises the persistent
protocols; the installed lane verified RunPrompt (protocol v2), CreateSession,
Send/Wait with same-key deduplication and Stop against it. Obey 0.6.0 and later
refuse a request whose context window is unknown (`CONTEXT_LIMIT_UNKNOWN`), so
the fixture sets `compaction.window_overrides` for its model.

Public Obey 0.15.0, installed by released Festival 0.3.46, passed the same lane
with `OBEY_REQUIRE_PERSISTENT=1`: RunPrompt on protocol v2, CreateSession,
Send/Wait with same-key deduplication, Stop, and typed `daemon_unavailable`
without auto-start. Its doctor report also advertises `session_min_context`,
`pools_status`, `machines_list`, `machines_status` and `usage_rollup` v1. The
lane does not call the pool, machine or usage reads; see
[compatibility](compatibility.md) for the separate live check of those calls.

Stable Obey 0.4.0 advertises only the v1 one-shot protocol, as did verified 0.3.0
and 0.2.5. Requiring live events must return typed `unsupported_capability` before
creating any session or issuing a provider request; the installed lane verifies
that refusal independently of the successful final-result run.
Persistent operations
are therefore a verified safe-refusal path, not a claim of released support.
Set `OBEY_REQUIRE_PERSISTENT=1` to make missing persistent support fail the check.
Pin the bootstrap release with `FESTIVAL_VERSION=0.3.46`; the default follows latest
Festival and stable Obey to detect future release regressions.

To certify the current release explicitly:

```sh
FESTIVAL_VERSION=0.3.46 OBEY_EXPECT_VERSION=0.15.0 just test installed
```

The expected version must match the Festival receipt before daemon startup; the
installed executable's version must also match that receipt. A mismatch fails
instead of silently certifying an older release. CI resolves the latest stable
Festival and Obey versions on its runner and passes only version strings into
the fixture, without credentials. Record `installed-release.json` and
`sdk-report.json` together to associate installation provenance with behavior.

The local 0.4.0 baseline passed on Linux arm64 with SDK b2de559 (same runtime as
SDK v0.1.0), public Obey source 6583d112ae82ac8539111f964a3a40cc904bae3f.
It verified the exact deterministic answer, one provider request, one persisted
turn with STOPPED cleanup, typed persistent refusal and offline no-autostart.
This establishes 0.4.0 transport compatibility; it does not establish automatic
provider/model discovery, enforced tools-off behavior or live Voice streaming.

GitHub Actions runs pure race tests and the installed check on Linux amd64 and
arm64 for pull requests, `main`, and nightly. A separate isolated macOS arm64 job
executes the existing native helper-child lifecycle suites. Artifacts retain
provenance and failure logs. The macOS job proves SDK process handling, not a
native installed-daemon integration.

The first run passed all four lanes, including the native helper-process suites;
see [native evidence](native-macos-evidence.md) for clean source, test counts and
executable hashes. The deterministic install-and-SDK VHS recording is embedded in
[PR #2](https://github.com/Obedience-Corp/obey-go-sdk/pull/2), with a separate fresh
PTY/pyte replay and persisted readback checks. The video opens Festival's TUI,
navigates Browse catalog to Obey, installs it, then runs the SDK consumer.
The original recording uses the identified candidate from
[installer PR #73](https://github.com/Obedience-Corp/festival-installer/pull/73).
That fix ships in installer **0.3.9**, included in Festival **0.3.26**. Automated CI retains the
released CLI installation path. Docker lacks systemd; the SDK check owns its
foreground daemon and does not claim automatic service setup passed.

## Persistent service integration

`tests/consumer/service` is an independent, SDK-only HTTP application. Run
`just test service` to build it through a local module archive under both supported
Go toolchains and exercise actual subprocess CLI/daemon interactions in disposable
containers. It imports no private Obey packages, protos, source replacements or
provider SDK. The archive is a local candidate, not a published installation.

The application owns its job journal. It fsyncs the original caller key before
Send, then saves the returned exact SessionRef, TurnRef and receipt, including
known partial identity on uncertain errors. Restarting the app reopens those refs
without submitting another turn. A saved exact TurnRef remains usable for read-only
State/Wait when optional key metadata is missing; explicit retry then refuses rather
than inventing a key. Retrying requires the original stored input/key and an explicit
request. Duplicate POST job IDs return stored state without submission.

HTTP request cancellation controls Wait and observation lifetime only. Separate
endpoints request approval decisions, turn cancellation and session stop. The app
requires an explicit approval boolean. Stop preserves daemon-managed child custody;
an independent session remains usable. Its loopback fixture server has no production
authentication claim. Never run its filesystem fixture paths directly on the host.

The registered lab scenario is `vhs/obey/go-sdk-persistent-service-om0002` in the
social-fitness-app camp. Its `just verify` selects one complete HTTP journey and
normalizes environment paths, identities and timestamps. Product tests remain here
and in the owning Obey harness. Set OBEY_SDK_SOURCE and OBEY_TEST_SOURCE to dedicated
worktrees; the wrapper records revisions and dirty provenance before execution.

Actual assertions cover a gated running turn and queued sibling, explicit approval,
request timeout and NDJSON detach without cancellation, app restart, missing-key
read-only recovery and retry refusal, wrong stored scope, selected cancellation,
selected stop and independent-session execution. Separate service cases establish
that the key journal precedes daemon acceptance and that old CLI/unavailable daemon
refusals survive app restart without hidden daemon startup or submission.

The fixture uses crash-provider/crash-model and a durable deterministic effect ledger.
Counts prove original identities, orchestration and no replay; they do not prove
semantic conversation memory, external tool effects or real-provider performance.
Fresh capability discovery and Ping timings are setup-only measurements; provider
latency is unmeasured. Public SDK source distribution has been verified separately
through the normal Go proxy and checksum database. Those certification gates are
complete. Versioned releases additionally require clean source, passing main CI
and the [published Go-module check](releasing.md).
