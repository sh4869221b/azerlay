# Same-user control

## Instance and transport

- [Paths](paths.go) require an absolute private XDG runtime directory. Keep
  directories at 0700 and the socket and lock at 0600. Check ownership, type
  and permissions. Both ends verify the effective UID with
  [SO_PEERCRED](peer_linux.go).
- Only the [exclusive instance owner](instance.go) may reclaim a stale socket.
  Require connection refusal at dial time and recheck the same private socket
  immediately before removal. Timeouts, bad responses or a replaced path do
  not qualify. Keep the lock inode across runs. [Probe](probe.go) only observes.
- [Protocol](protocol.go) and [response decoding](protocol_response.go) use
  one bounded LF-terminated JSON request and response per connection. Reject
  unknown or duplicate fields and validate version, request ID and result
  shape. Preserve absolute deadlines. Never replay a mutation automatically
  after a lost response. Keep the protocol version, status schema and CLI report
  schema distinct. Report static diagnostics without underlying causes or raw
  requests.
- [Server](server.go) stops accepting and joins handlers before invoking
  foreground cleanup. Preserve that ordering on cancellation and quit.

## Session state

[Controller](controller.go) owns requested visibility. Report observed mapping
and application of the empty input region separately. Neither a successful
visibility request nor a GDK call proves compositor presentation. A reload
response acknowledges a request, not successful configuration publication.
[Status](status.go) reads published data without performing I/O or GTK work.
Keep unavailable metrics null and keep [rates](../live/metrics.go) separate
from runtime generation. Dropped count records detected invalidations.

[Startup selection](local_selection.go) honors an explicit imported selection.
In auto mode try the configured local definition and matching last-good state
before the saved import and the newest loadable single-profile import. Preserve
local failure diagnostics on successful fallback. A configured imported ID
requires an exact unique match. Local-only mode cannot select imports. Config
reload does not replace the startup source selection.

Resolve a requested imported profile before switching. On success stop and
join local watching so late events cannot override the session selection.
Keep the saved import selection unchanged. Publish immutable
[profile snapshots](render_state.go) and preserve the current selection on failure.

Exercise IPC changes with the protocol, instance, probe and server tests plus
the [executable integration tests](../../cmd/azerlay/control_integration_test.go).
