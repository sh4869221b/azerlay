# Azerlay design

The code, its tests and the applicable `AGENTS.md` files are the source of truth
for the current design. Code defines executable behavior and exact values.
These files explain ownership, constraints and why the boundaries matter.

Read this file and the guides on the path to the files you change. A closer
guide specializes its subtree. For a change across boundaries, check both
sides. Keep a shared rule at the nearest common ancestor. Add a local guide
only for constraints specific to that subtree. Update the owning guide alongside
a design change, leaving implementation details and examples in code and tests.

Develop from these guides and the code, including tests, build scripts and
workflows. Keep user instructions in the root `README.md`. Use Git history
and GitHub Releases for changes. When changing a public contract, update its
implementation, tests and affected user instructions together. For issue work, check the
assigned scope, dependencies, blockers, acceptance criteria and required
research first. Introduce packages only for implemented behavior.

## Acceptance and evidence

Track outstanding requirements and verification results in the relevant
GitHub issue. Older issues may reference retired documents. Use the scope
and criteria in the issue, record results there and preserve reproducible
behavior in the owning tests. Keep private data out of evidence.

- Import and corruption (AC-001/002, #150) require restoring names, labels
  and WASD settings from the 41-input str16 case and rejecting corrupt str32
  without saving. The observed 43-input str32 export covers a different case.
- Check version-specific conversion (AC-003) in the [adapter tests](internal/profileadapter/)
  and safe local selection and recovery (AC-004) in the [source tests](internal/profilesource/).
  Preserve Unknown values and report unsupported local formats with import guidance.
- Device recovery, ambiguity, config recovery and access (AC-005/009/011/012)
  require separate tests for observation loss, static mapping, retained state
  and fresh opens as the active seat user. See the [input guide](internal/input/AGENTS.md).
- Game visibility (AC-006) does not prove click-through or non-interference
  (AC-007/008, #151). Check both with a real game. Detailed performance
  (#132) and live analog input (AC-010) remain outside v1.
- Preserve bounded fuzzing and same-user IPC (AC-013). Runtime network
  observation (AC-014, #152), native doctor checks (AC-015, #153) and
  distribution (AC-016, #154–156) need their own evidence.

## System boundaries

Azerlay is a Linux/Wayland overlay for the left-hand Azeron Cyborg II.
The initial target is x86-64 Arch/CachyOS with Hyprland. Sway is a test
fixture. Do not claim right-hand, Niri or Ubuntu support from synthetic tests.

One Go executable runs the foreground overlay. Other invocations can inspect
profiles and devices offline or control that process over a same-user Unix
socket. Keep configuration in TOML and local state under XDG paths. No Web UI,
database, separate daemon, external network traffic or telemetry.

- [Executable](cmd/azerlay/AGENTS.md) owns process lifetime, signals, native
  startup and dispatch to the GTK main thread.
- [Internal packages](internal/AGENTS.md) own CLI behavior, profile conversion,
  configuration, device admission, state assembly and rendering. Local guides
  cover [profile storage](internal/profilesource/AGENTS.md),
  [physical input](internal/input/AGENTS.md) and [control](internal/control/AGENTS.md).
- [Build and release tools](scripts/AGENTS.md) connect the
  [workflows](.github/workflows/) to [packaging](packaging/). Keep the
  [udev rule](packaging/udev/71-azerlay.rules) scoped to the admitted interface.

MyGo Native UI is the selected migration target (#201). Keep the current
GTK4/Cairo path as the working reference until #208 establishes parity.
The [synthetic comparison](scripts/mygo-probe/) runs separately from the
application. Preserve the Go input, profile, configuration and control
boundaries through the migration. Do not introduce a WebView.

## Invariants across packages

- Observe only qualified interface04 hidraw reports, read-only. Never use evdev,
  monitor general keyboards, grab, remap, inject, request HID reports or write
  device or Azeron settings. Require neither root, permanent `input` group
  membership nor `uinput`. Diagnostics and reconnect obey the same limits.
- Physical state is last observed. Keep it independent of static assignments.
  Never infer a press from a binding or a release from silence.
- Reject incomplete imports. Failed reloads preserve the last validated state.
  Keep raw schema interpretation behind version-specific adapters.
- Keep GTK objects on the locked main OS thread and application CGo inside
  `internal/layershell`. Draw callbacks do no I/O, parsing or waiting.
- Preserve stable error codes and privacy-safe reports. Keep raw exports,
  complete event streams, macro contents, full user labels and private Azeron
  data out of logs. Use synthetic, privacy-safe public fixtures only.
- Preserve the unofficial-project notice, MIT terms for Azerlay material and
  third-party terms. Follow the [release boundary](scripts/AGENTS.md#release-boundary)
  for distribution changes. Distinguish synthetic coverage, hardware
  observations and release qualification.

## Verification

Use Go 1.27.x. Check [go.mod](go.mod) and the [CI workflow](.github/workflows/ci.yml)
for exact versions and commands. On Arch/CachyOS the native build and test
dependencies are `go gcc pkgconf gtk4 gtk4-layer-shell gobject-introspection
sway dbus`. From the repository root, build and check the CLI with
`CGO_ENABLED=1 go build -o /tmp/azerlay ./cmd/azerlay` and `/tmp/azerlay version`.
Keep tests colocated and deterministic. Parallelize isolated cases. Start
with the affected packages.

- Core packages and their tests must work without GTK or CGo. For example,
  `CGO_ENABLED=0 go test -shuffle=on -count=1 ./internal/cli`.
- For native integration run as a non-root user with the native dependencies,
  Sway and D-Bus. For example,
  `scripts/test-wayland.sh go test -race -shuffle=on -count=1 ./cmd/azerlay`.
- For broader checks use `gofmt -l .`, `go vet ./...`, the CI Staticcheck
  installation, `scripts/test-wayland.sh go test -race -shuffle=on -count=1 ./...`
  and `go build ./cmd/azerlay`. Hardware tests require explicit opt-in.
- When packages move, keep each root-module package in exactly one of the
  [core](scripts/ci-core-packages.txt) or [native](scripts/ci-native-packages.txt)
  lists. Run `python3 scripts/ci_check_packages.py` in the native environment.
