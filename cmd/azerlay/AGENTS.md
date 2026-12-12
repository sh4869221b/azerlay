# Executable and native lifetime

[main.go](main.go) locks the main OS thread and owns process exit. Pass the
version, streams and synchronous startup callback to [cli.Run](../../internal/cli/cli.go).
Only a valid non-help `run` invokes it. Keep argument parsing, report formatting
and non-GUI commands in `internal/cli`. Preserve SIGPIPE handling for device,
doctor and foreground output so write failures reach the caller.

## Foreground ownership

Follow [run.go](run.go) through both partial startup and normal shutdown.

1. Check the Wayland environment and install signal cancellation. Acquire the
   [instance lock](../../internal/control/instance.go) before loading config.
   A responsive existing owner supplies status and ends this invocation.
2. Start configuration and profile selection. Create a hidden GTK window and
   attach the observer. Start the device source and live coordinator before
   serving control requests. Report startup through the CLI writers.
3. Once serving, stop accepting requests and join handlers before closing the
   coordinator (which joins input), controller and config manager. Before that
   handoff the startup path owns cleanup. Remove GLib sources and disconnect
   callbacks before destroying the window. Release the instance lock last.

## GTK handoff

[live.go](live.go) schedules at most one pending GLib dispatch. Consume the
latest view on the main thread. Apply visibility and placement promptly even
when a frame timer is pending. Rate-limit changed visible content using the
configured refresh cap. Idle work and status reads must not request redraws.

Use the existing process tests here for exit status, pipes, socket lifetime and
wire reports. Use [run_native_test.go](run_native_test.go) for visibility and
placement and [run_live_native_test.go](run_live_native_test.go) for the live
pipeline and shutdown. Run the live tests from the repository root.

```sh
scripts/test-wayland.sh go test ./cmd/azerlay -run '^TestRunLiveOverlay(Native|Latency)$' -count=1 -v
```

Set `AZERLAY_TEST_LIVE_EVIDENCE` to retain captures and timing output. To use an
existing compositor, run `go test` directly with `AZERLAY_TEST_WAYLAND_DISPLAY`
set to its absolute socket path and optionally set `AZERLAY_TEST_LIVE_MONITOR`
to the connector. These tests drive synthetic reports and measure read-to-GTK-draw
time. Physical button-to-screen latency needs separate hardware evidence.

Keep CLI grammar and callback-only tests in [internal/cli](../../internal/cli/).
