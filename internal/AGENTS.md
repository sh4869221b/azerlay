# Package boundaries

The paths below are relative to `internal/`. Core packages, including their
tests, cannot import native packages or gotk4 even transitively. The native
side consists of the [executable](../cmd/azerlay/AGENTS.md), `live`, `overlay`,
`renderer` and `layershell`. The coordinator uses renderer types but owns no GTK
objects.

## Commands and configuration

- [cli](cli/cli.go) owns commands, help, exit codes and checked text/JSON
  writes. Preserve the [token grammar](cli/command.go), including literal
  values, stdin, `--` and JSON errors. Keep help and usage errors free of
  startup effects. Use the [device report tests](cli/devices_report_test.go)
  and [doctor integration tests](../cmd/azerlay/doctor_integration_test.go) for public field names,
  nullability and error codes.
- [diagnostics](diagnostics/checks.go) inspects next-start settings and live
  status separately. Doctor must not create state, repair storage, reclaim
  sockets, consume reports or change the running session. Only an explicit
  per-invocation `--include-bindings` enables binding details.
- [config](config/config.go) defines schema and defaults. [Load](config/load.go)
  validates the complete file without writing it. Apply defaults only to
  omitted fields and preserve unknown keys as warnings. [Path resolution](config/paths.go)
  uses the explicit or XDG path without creating anything. Setting a legacy
  `input.source` or selecting a right-hand layout does not extend runtime support.
- [Watch](config/watch.go) registers the parent before the initial load to see
  atomic replacement. [Manager](config/manager.go) distinguishes accepted
  reload requests from committed configuration generations. Keep at most one
  active load and one latest pending request. Reject obsolete results and retain
  the last good configuration and warnings on failure. Configuration and local
  profile watches have independent lifetimes.
- [control](control/AGENTS.md) owns IPC, requested visibility and active
  selection. [profilesource](profilesource/AGENTS.md) owns durable state.

## From untrusted bytes to a profile

1. [profiledecode](profiledecode/decode.go) returns owned JSON and a provisional
   root. Text accepts JSON or the supported Base64 forms. Reader/file input
   also admits binary LZMA-Alone. Choose one route deterministically. Enforce
   source, compressed, dictionary and output limits before trusting lengths.
   Require complete decompression, one exact [MessagePack String](profiledecode/msgpack_string.go)
   for compressed input, valid UTF-8 and a single unambiguous JSON root.
   Never scan for a brace, accept trailing data or retry via another format.
   On failure return a zero `Document`. Keep `DecodeError.Error()` code-only
   and preserve I/O causes through `Unwrap`.
2. [profileraw.Parse](profileraw/parse.go) independently validates the root
   and rejects disagreement. Require exactly one shape, `profiles` or
   `inputs` with `id` or `name`. Preserve unknown fields and scalar tokens.
   Enforce structural bounds and reject duplicate decoded keys before
   information is lost to map decoding.
3. [profileadapter](profileadapter/normalize.go) interprets only evidenced
   Software 2.0.2 export and [local JSON](profileadapter/local.go) forms.
   A version-like field or synthetic fixture cannot establish compatibility.
   Preserve opaque data and distinguish Unknown from explicit Unbound. Bound
   macro and array work before interpretation. Consumers of [profile](profile/model.go)
   use normalized fields and leave raw references opaque.

Keep [entry-point equivalence](profiledecode/entrypoints_test.go),
[binary/text routing](profiledecode/classification_test.go) and the decoder,
raw parser and adapter fuzz targets aligned with their respective boundaries.
Keep public fuzz regression seeds minimal and synthetic. Exclude private
failure inputs from the repository, logs and CI artifacts. The
[LZMA fixture generator](profiledecode/testdata/generate/main.go) preserves
the exact-limit and one-byte-overflow cases without recompressing them in
ordinary tests.
When decoding or normalization semantics change, update the corresponding
[cache revision](profilesource/codec.go) so existing imports can be reinterpreted.

## Static assignments and live observations

- [layout](layout/embed.go) provides the validated left-hand physical map.
  [matching](matching/index.go) uses source identity and checks any supplied
  pin. Array order or a pin alone cannot establish identity. Preserve unresolved
  controls, duplicate candidates and trigger distinctions.
- [gameprofile.Resolve](gameprofile/resolve.go) uses an explicit input-ID and
  trigger override, then the source label. Leave missing labels empty. Display
  the actual assignment through `BindingDisplay` independently.
- [device](device/open_linux.go) admits USB `16d0:12f7:0111`, interface `04`
  and the qualified report descriptor. Open read-only, nonblocking and
  close-on-exec. Verify the retained descriptor against fresh sysfs and
  kernel metadata to detect replacement. Probes never consume reports.
  [Reconnect](device/reconnect_linux.go) follows a unique serial when known,
  otherwise the same USB parent, even if the hidraw number changes. Count
  unreadable duplicates when checking serial ambiguity. A same-parent match
  gives no serial-level assurance.
- [input](input/AGENTS.md) publishes immutable physical observations.
  [live](live/coordinator.go) combines the latest config, selection, layout
  and input, discarding work from obsolete config, profile or device generations.
  [Assembly](live/snapshot.go) caches static assignments separately from
  physical projection. Counter-only changes preserve the render snapshot.
  [Device settings](live/device_linux.go) replace the reader only after joining
  the old one. With automatic reconnect disabled, a failed or ended session
  stays unavailable until a different device configuration is adopted.

## Presentation

[overlay](overlay/window.go) owns GTK windows, monitors and signal lifetimes.
An empty monitor selector delegates to the compositor. For explicit selection,
prefer a unique connector, then a unique description. Stay hidden on ambiguity
or absence and retain the visibility request across monitor loss. Reapply an
empty input region on map and placement changes.

[layershell](layershell/bridge.go) initializes the overlay before realization,
with namespace `azerlay`, keyboard mode none and exclusive zone -1. Replace
every anchor and margin when applying placement. Keep the transfer-none surface
reference on the direct GTK wrapper path to preserve `checkptr` compatibility.
[overlay/render.go](overlay/render.go) retains hidden content without preparing
frames. Prepare [renderer](renderer/frame.go) frames on the owner thread outside
the draw callback, then draw the prepared frame with Cairo. Keep physical markers
separate from static assignment markers and apply opacity once to the content.

For rendering changes, use [Cairo samples](renderer/render_test.go) and
[scaled Wayland tests](overlay/native_render_test.go). Set `AZERLAY_RENDER_QA_DIR`
to an output directory to retain captures. Keep gtk4-layer-shell ahead of
libwayland-client in native load order.
