# Physical observations

[Session](session_linux.go) takes ownership of the selected descriptor from
[device](../device/open_linux.go), including on setup failure. Keep one reader
and reduce reports in order. The operating prerequisites are official Azeron
Software 2.0.2 in SOFTWARE mode and displayed firmware 111. Opening a readable
descriptor cannot establish mode, firmware or notification readiness.

## Observation rules

[physical_report.go](physical_report.go) admits type 57 button reports for the
validated left-hand layout, excluding `stick.main`. Ignore unrelated vendor
types and uninterpreted padding. Keep validity checks in the decoder and
[reducer](reducer.go) transitions explicit.

| Event | Knowledge after the event |
| --- | --- |
| Initial open or reopen | Connected, all controls unknown |
| Valid report | Update just its source, preserving other known observations |
| Suspected counter gap, wrap or reset | Discard older observations before applying the current report |
| Malformed physical report | Invalidate all observations within the session |
| Read failure or disconnect | Unavailable, all controls unknown |
| Silence | No change, even if a final release was lost |

Publish immutable [snapshots](snapshot.go). Consumers may skip intermediate
publications, but the reducer must see ordered events. Copy mutable slices or
maps at the access boundary. [ProjectPhysical](matching.go) works independently
of profile availability and output candidates. Never derive analog movement,
output keys or macro/trigger progress from these reports.

## Reconnect

[Managed](managed_linux.go) retains the selected reconnect target. Close and
join the previous session before replacing it. Advance the device generation
only on successful replacement. Keep the profile generation unchanged. Expose
cleanup failures even after recovery. `Session.Close` cancels the read, joins
the reader and publishes disconnected unknown state before `Done`. Read terminal
errors only after `Done`.

Use the decoder, session and managed tests for synthetic coverage. Keep the
[hardware test](physical_hardware_linux_test.go) owner-operated and opt-in.
With the qualified device and official software running, the owner runs the
following from the repository root and follows the prompts for presses,
releases, unplug and reconnect.

```sh
AZERLAY_TEST_PHYSICAL_HID=1 go test -v ./internal/input -run '^TestPhysicalHardwareLifecycle$' -count=1 -timeout=5m
```

The timing starts at the observed hidraw endpoint add and ends at managed
reopen. Separately verify the return of fresh press and release notifications.
