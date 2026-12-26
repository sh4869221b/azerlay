# Azerlay

See your Azeron Cyborg II assignments and last-observed button presses over a
Wayland game. The overlay starts hidden and keeps keyboard focus and pointer
input with the application underneath. It reads the controller passively and
leaves Azeron settings unchanged. Normal operation is offline with no telemetry.

[Quick start](#quick-start) · [Installation](#native-installation) ·
[Configuration](#configuration) · [Profiles](#profile-export-cli) ·
[Labels](#game-profile-label-overrides) · [Devices](#device-cli) ·
[Controls](#run-and-control-cli) · [Doctor](#doctor-cli) ·
[Troubleshooting](#troubleshooting)

## Status

The following setup is the v1 target. There is no published release assumed
by this guide. Build a local package or archive from a source checkout.

| Component | What to use |
| --- | --- |
| Desktop | Arch Linux or CachyOS on x86-64, Wayland and Hyprland with GTK4 and gtk4-layer-shell |
| Device | Left-hand Cyborg II, USB `16d0:12f7:0111`, interface 04 with the supported HID descriptor |
| Azeron | Software 2.0.2, displayed firmware 111. Keep the official software running in **SOFTWARE mode** for notifications. |
| Profile | A supported 2.0.2 export or an explicitly selected saved JSON definition. Only the observed formats are supported. |

Azerlay can highlight 30 physical buttons without an active profile. Each
button starts unknown, including after reconnect. Its highlight changes on a
report for that button. A lost final release can leave it highlighted. A
readable device alone cannot confirm that notifications are running. Live
analog movement, output keys, and long, double or macro execution are outside
the supported input data.

The overlay appeared above Cyberpunk 2077 in borderless mode on Hyprland
0.56.2 with GTK 4.22.5 and gtk4-layer-shell 1.3.0. A separate GTK test
confirmed pointer pass-through and keyboard focus retention. In-game input
delivery, latency, fullscreen, VRR, HDR, Direct Scanout and Gamescope behavior
remain unverified. Niri, KDE, Ubuntu and right-hand models are outside v1.
Sway is used for testing.

### Rendering roadmap

The current executable uses GTK4 and Cairo. [MyGo Native UI](https://github.com/sh4869221b/azerlay/issues/201)
is the selected direction for the next renderer. [Application integration](https://github.com/sh4869221b/azerlay/issues/208)
will retain the current backend until the replacement passes the existing
display and input checks, including [real-game verification](https://github.com/sh4869221b/azerlay/issues/151).
No configuration or installation changes are needed for this decision.

The optional [comparison programs](scripts/mygo-probe/) use synthetic data.
They do not open the controller or load saved profiles. From a source
checkout with Go 1.27.5, the native build dependencies, Sway and D-Bus, run
the following as a non-root user.

```sh
out=$(mktemp -d)
CGO_ENABLED=1 go -C scripts/mygo-probe build -o "$out/current" ./current
CGO_ENABLED=0 go -C scripts/mygo-probe build -o "$out/" ./mygo ./monitor
scripts/test-wayland.sh "$out/current"
scripts/test-wayland.sh "$out/mygo"
scripts/test-wayland.sh env PROBE_POSITIONS=1 "$out/monitor"
```

Run the binaries directly on Hyprland to compare the same synthetic scene.
The MyGo probe defaults to CPU rendering. Run `MYGO_GPU=1 "$out/mygo"` to
request GPU rendering. Both paths still need GTK4 and gtk4-layer-shell.
The probes report process CPU, resident memory, available process GPU
counters and time to the draw callback. These measurements exclude compositor
work and physical input-to-screen latency.

For a visual check, set `CAP=1` and choose a `SAMPLE` from
[`TestRenderSamples`](internal/renderer/render_test.go), for example
`CAP=1 SAMPLE=compact-light "$out/mygo"`. Compare with the fixed-size
reference images from `AZERLAY_RENDER_QA_DIR="$out" go test -count=1 -run
'^TestRenderSamples$' ./internal/renderer`. The live GTK probe uses its
natural window size. To check reconnection, run `"$out/monitor"` with
`PROBE_OUTPUT` set to a connector and optionally `PROBE_DESCRIPTION=1`
to follow its description. Use virtual outputs for disconnect tests.

See [the v1 roadmap](https://github.com/sh4869221b/azerlay/milestone/1)
for remaining release checks.

## Quick start

1. [Install Azerlay](#native-installation), connect your controller and start
   the official software in SOFTWARE mode.
2. [Create the configuration](#configuration-and-optional-autostart). The
   minimum file contains just `schema_version = 1`.
3. Run `azerlay devices list` and `azerlay doctor --json` as your usual user.
   [Doctor](#doctor-cli) can return 1 for unimplemented checks.
4. To show assignments, [import an export](#profile-export-cli) or
   [choose a saved definition](#profile). You can skip this for highlights alone.
5. Run `azerlay run --foreground` in your Wayland session. In another terminal
   run `azerlay show`, then `azerlay status --json`. Use `azerlay hide` to hide
   the overlay or `azerlay quit` to stop the process.

For automatic startup, choose one of the [user service or Hyprland options](#configuration-and-optional-autostart).

## Native installation

The Arch package and manual archive both need GTK4, gtk4-layer-shell and
their shared-library dependencies on the destination. The example version
`0.0.0` identifies a local build.

From a source checkout, install the build dependencies and use Go 1.27.x.
Check `go version` before building.

```sh
sudo pacman -S --needed base-devel go pkgconf gtk4 gtk4-layer-shell gobject-introspection pacman-contrib
go version
archive_dir=$(mktemp -d)
scripts/package.sh 0.0.0 "$archive_dir"
```

This produces `azerlay-0.0.0-source.tar.gz` and
`azerlay-0.0.0-linux-x86_64.tar.gz`, each rooted at `azerlay-0.0.0/`.
The source archive includes current working files and embedded assets, without
Git metadata, `.omo`, or the output directory. Existing final archives are
refused. Other versions must be explicit numeric dotted versions, optionally
with a prerelease suffix.

### Arch package

Build as an ordinary user, then install the result with pacman.

```sh
build_dir=$(mktemp -d)
cp packaging/arch/PKGBUILD "$archive_dir/azerlay-0.0.0-source.tar.gz" "$build_dir/"
(cd "$build_dir" && updpkgsums && makepkg --verifysource && makepkg --cleanbuild)
sudo pacman -U "$build_dir/azerlay-0.0.0-1-x86_64.pkg.tar.zst"
azerlay version
```

`updpkgsums` replaces the clearly named checksum placeholder in the temporary
recipe with the normal makepkg source checksum. Keep the source archive beside
that recipe. Maintainers changing the version must update `pkgver` and the local
source before generating checksums. No remote release URL or `SKIP` is used.

The package installs `/usr/bin/azerlay`,
`/usr/lib/systemd/user/azerlay.service`, `/usr/lib/udev/rules.d/71-azerlay.rules`,
and documentation under `/usr/share/doc/azerlay/`. The unresolved desktop
template stays under `/usr/share/azerlay/integration/`, outside applications.
Installation neither enables nor starts the service.

### Manual binary archive

On a destination with the native runtime libraries installed:

```sh
sudo pacman -S --needed gtk4 gtk4-layer-shell libgirepository
tar -xzf "$archive_dir/azerlay-0.0.0-linux-x86_64.tar.gz" -C "$archive_dir"
install -Dm755 "$archive_dir/azerlay-0.0.0/bin/azerlay" "$HOME/.local/bin/azerlay"
"$HOME/.local/bin/azerlay" version
```

Add `$HOME/.local/bin` to the shell's PATH if needed. The archive's `integration/`
directory contains the permission rule, user-unit template and desktop template.
An administrator can install the permission rule explicitly:

```sh
sudo install -Dm644 "$archive_dir/azerlay-0.0.0/integration/71-azerlay.rules" /etc/udev/rules.d/71-azerlay.rules
sudo udevadm control --reload-rules
```

Reloading does not by itself reapply permissions to an existing node. Reconnect
the device and enumerate again, or follow the
[targeted permission checks](#permission-checks).
Do not install `io.github.@OWNER@.azerlay.desktop.in` as a launcher; application
identity has not been finalized.

### Configuration and optional autostart

Create the default configuration explicitly, preserving an existing file:

```sh
case "${XDG_CONFIG_HOME:-}" in
  /*) config_home=$XDG_CONFIG_HOME ;;
  *) config_home=$HOME/.config ;;
esac
mkdir -p "$config_home/azerlay"
if [ ! -e "$config_home/azerlay/config.toml" ]; then
  (set -C; printf 'schema_version = 1\n' > "$config_home/azerlay/config.toml")
fi
```

A missing saved profile is allowed; raw physical highlights remain available.
`run` displays the selected profile and raw observations, but readable hardware
does not initialize notifications.
The raw input library requires the official Azeron Software in SOFTWARE mode
and publishes last-observed state, with the loss limits described above.

For the manual archive, substitute the absolute binary directory into the unit:

```sh
mkdir -p "$config_home/systemd/user"
sed "s|@BINDIR@|$HOME/.local/bin|g" "$archive_dir/azerlay-0.0.0/integration/azerlay.service.in" > "$config_home/systemd/user/azerlay.service"
```

The installed unit's `ExecStart` must contain the actual absolute binary path,
not a literal `~` or `$HOME`. The Arch package already uses `/usr/bin`.
In the active Wayland terminal, confirm the session and target first:

```sh
printf 'WAYLAND_DISPLAY=%s\nXDG_RUNTIME_DIR=%s\n' "$WAYLAND_DISPLAY" "$XDG_RUNTIME_DIR"
loginctl show-session "$XDG_SESSION_ID" -p Active -p Seat
systemctl --user is-active graphical-session.target
```

A one-off service start requires a reachable display and a runtime directory
owned by the current user. An inactive `graphical-session.target` does not
prevent this manual start: `After` and `PartOf` do not require that target.
Import the variables actually set in the session, then start and inspect the
application:

```sh
systemctl --user import-environment WAYLAND_DISPLAY
if [ -n "${XDG_CURRENT_DESKTOP:-}" ]; then
  systemctl --user import-environment XDG_CURRENT_DESKTOP
fi
systemctl --user daemon-reload
systemctl --user start azerlay.service
azerlay status --json
azerlay quit
```

After normal quit the service becomes inactive and the control socket is
removed. To opt into future session startup, explicitly run
`systemctl --user enable azerlay.service` only when the compositor manages an
active `graphical-session.target`. The unit follows that graphical session
lifecycle; enabling it does not start the target.

If plain Hyprland does not manage this target, use its foreground autostart
alternative in your own Hyprland configuration, with an actual absolute path:

```ini
exec-once = /usr/bin/azerlay run --foreground
```

For a manual installation, replace `/usr/bin/azerlay` with the expanded absolute
`$HOME/.local/bin/azerlay` path. Do not combine both autostart routes or force
`graphical-session.target` active just for Azerlay.

### Removal

Remove any Hyprland `exec-once` entry you added. For the service route:

```sh
systemctl --user disable --now azerlay.service
```

Remove an Arch installation with `sudo pacman -R azerlay`. For a manual
installation, remove only the files you installed:

```sh
rm -- "$HOME/.local/bin/azerlay" "$config_home/systemd/user/azerlay.service"
sudo rm -- /etc/udev/rules.d/71-azerlay.rules
```

If you did not install a manual unit or rule, omit its removal command.
Then run `systemctl --user daemon-reload` and
`sudo udevadm control --reload-rules`; reconnect/re-enumerate or reapply to the
identified node as above. User configuration and saved imports are retained.
Removing an ACL does not invalidate descriptors that were already open.

## Configuration

### File location

`run` and `doctor` accept `--config PATH` or `--config=PATH`. Relative paths
start in the current working directory. Without a path, Azerlay uses
`$XDG_CONFIG_HOME/azerlay/config.toml` if the base is absolute, otherwise
`$HOME/.config/azerlay/config.toml`. It never creates or rewrites this file.

Use integer `schema_version = 1`. Omitted settings use the defaults below.
Explicit zero, false and empty strings keep their supplied values. Unknown
keys produce warnings. Invalid TOML, types, versions, ranges or enum values
fail validation. Ranges include both endpoints. For example, to put a compact
overlay in the upper-right corner, use this configuration.

```toml
schema_version = 1

[overlay]
anchor = "top-right"
mode = "compact"
opacity = 0.8

[appearance]
high_contrast = true
```

### Device

| Key | Default | Meaning and accepted values |
| --- | --- | --- |
| `device.model` | `"cyborg-ii"` | Device model; only `"cyborg-ii"`. |
| `device.hand` | `"left"` | Hand; `"left"` or `"right"`. |
| `device.serial` | `""` | Device serial identifier; an opaque string. |
| `device.auto_reconnect` | `true` | Automatic reconnect setting; boolean. |

Both `device.hand` values are accepted configuration, not a hardware-support
claim. Formal v1 support is left-hand Cyborg II only; right-hand support is
deferred beyond v1.

### Input

| Key | Default | Meaning and accepted values |
| --- | --- | --- |
| `input.source` | `"auto"` | Accepted legacy setting: `"auto"` or `"evdev"`; neither value starts evdev. Runtime input is raw-only. |
| `input.refresh_hz` | `60` | Maximum changed-content render request frequency; integer `30`, `60`, or `120`. Idle does not request redraws. |
| `input.show_ambiguous` | `true` | Ambiguous-input visibility setting; boolean. |

### Profile

| Key | Default | Meaning and accepted values |
| --- | --- | --- |
| `profile.source` | `"auto"` | Profile source setting; `"auto"`, `"imported"`, or `"local"`. |
| `profile.selected_id` | `""` | Exact imported profile ID; an opaque string. |
| `profile.local_store_path` | `""` | Azeron Software userData root; empty enables root detection. |
| `profile.local_device` | `""` | Selected device directory component. |
| `profile.local_profile_file` | `""` | Selected final filename, `profile_<id>.json`. |
| `profile.game` | `"bodycam"` | Game identifier; an opaque string. |
| `profile.watch` | `true` | Watch the selected local file; boolean. |

The device and filename must both be empty or both supplied. Each is a single
path component: absolute paths, separators, NUL, `.` and `..` are rejected.
`selected_id` conflicts with a local pair or `source = "local"`; a local pair
conflicts with `source = "imported"`. A root alone never selects a profile.

```toml
schema_version = 1
[profile]
source = "local"
local_store_path = "/home/example/.config/Azeron Software"
local_device = "example-device"
local_profile_file = "profile_example-id.json"
```

The root is userData, not `Storage` or a database directory. Relative explicit
roots resolve once from the startup working directory, without environment or
`~` expansion and without directory creation. An explicit root never searches
elsewhere. An empty root checks absolute `$XDG_CONFIG_HOME/Azeron Software` and
`$HOME/.config/Azeron Software`. Aliases of the same directory count once;
two distinct roots containing the selected path are ambiguous.

At startup, a nonempty `selected_id` must match exactly one imported profile ID;
failure is sticky. Explicit `imported` uses the saved source and ordinal when
the ID is empty. Explicit `local` loads only the exact ref or its matching durable
last-good definition, with no implicit import fallback. `auto` tries the exact
local ref, matching local last-good, saved imported selection, then the newest
loadable single-profile import if saved selection is unavailable. Multi-profile
imports without a saved ordinal are skipped. A corrupt import index remains a
storage error. Local failure stays visible when initial auto fallback succeeds.

Saved definitions live under
`Storage/DevicesStorage/<device>/ProfileStorage/profile_<id>.json` within
userData. The file must be a regular JSON file up to 16 MiB with a matching
ID and a supported Software 2.0.2 change history. Azerlay reads it twice
200 ms apart and accepts matching validated contents. It never follows the
official UI's active or favorite selection or writes into Azeron storage.

Azerlay saves the last valid definition in `$XDG_STATE_HOME/azerlay/last-good.json`
or `$HOME/.local/state/azerlay/last-good.json`. It can restore that state
on restart only for the same policy, root, device and file. Failed updates
retain the last good profile and report degraded status. Disabling
`profile.watch` leaves configuration watching enabled.

### Overlay

| Key | Default | Meaning and accepted values |
| --- | --- | --- |
| `overlay.monitor` | `""` | Monitor identifier; an opaque string. Empty means no explicit monitor selection; loading does not detect a monitor. |
| `overlay.anchor` | `"bottom-right"` | Placement anchor; `"top-left"`, `"top"`, `"top-right"`, `"left"`, `"center"`, `"right"`, `"bottom-left"`, `"bottom"`, or `"bottom-right"`. |
| `overlay.margin_x` | `24` | Horizontal margin; integer from `-16384` to `16384`. |
| `overlay.margin_y` | `24` | Vertical margin; integer from `-16384` to `16384`. |
| `overlay.scale` | `1.0` | Overlay scale; finite number from `0.25` to `4`. |
| `overlay.opacity` | `0.88` | Opacity; finite number from `0` to `1`. |
| `overlay.mode` | `"normal"` | Display density; `"compact"`, `"normal"`, or `"detailed"`. |
| `overlay.show_profile_name` | `true` | Profile-name visibility setting; boolean. |
| `overlay.show_status` | `true` | Status visibility setting; boolean. |
| `overlay.show_unbound` | `false` | Unbound-control visibility setting; boolean. |

### Appearance

| Key | Default | Meaning and accepted values |
| --- | --- | --- |
| `appearance.theme` | `"dark"` | Theme; `"dark"` or `"light"`. |
| `appearance.font_scale` | `1.0` | Font scale; finite number from `0.25` to `4`. |
| `appearance.high_contrast` | `false` | High-contrast setting; boolean. |

### Diagnostics

| Key | Default | Meaning and accepted values |
| --- | --- | --- |
| `diagnostics.log_level` | `"info"` | Log level; `"error"`, `"warn"`, `"info"`, `"debug"`, or `"trace"`. |
| `diagnostics.include_bindings` | `false` | Binding-diagnostics setting; boolean. Does not enable disclosure in `doctor`. |

### Reloading settings

Azerlay watches the configuration directory for edits and file replacement.
Run `azerlay reload --json` to request a reload manually. Check
`result.last_reload` in `azerlay status --json`. The request is applied when
`config_generation` reaches the requested `request_generation`. Invalid edits
retain the previous settings in memory. Fix the file and save it again.
A watch failure requires a restart.

Restart to change the configured profile source or selection. To switch
imports just for the running session, use [profiles select](#run-and-control-cli).
Game label overrides are reread on a successful configuration reload.

### Overlay appearance

Leave `overlay.monitor` empty for compositor placement. An explicit selector
matches a unique connector first, then a unique description. A missing or
ambiguous monitor keeps the overlay hidden until the selection is available.

| Display | Meaning |
| --- | --- |
| Dashed outline and `?` | No confirmed physical observation |
| Hollow dot | Last observed released |
| Filled dot and thick outline | Last observed pressed |
| Upper-right `-`, `?` or `A` | Static unbound, unknown or ambiguous assignment |

Compact mode shows the primary label or the actual assignment if the label
is empty. Normal adds a dedicated assignment line. Detailed adds triggers
and other assignments as space permits. Long text may be shortened. The stick
shows configured metadata only. `overlay.scale` sizes the overlay and
`appearance.font_scale` sizes text. The refresh setting caps changed content,
so idle periods do not require continuous redraws.

## Profile export CLI

Both `validate` and `import` take one source, either a file, `-` for stdin or
literal `--text` input. Use the exact Software release that produced the export.
Replace `profile.azeron` with your file and choose its one-based profile number.
The example imports the first profile.

```sh
azerlay validate --software-release 2.0.2 profile.azeron --json
azerlay import --software-release 2.0.2 --profile-index 1 profile.azeron --json
azerlay validate --software-release 2.0.2 - --json < profile.azeron
```

`validate` lists every normalized profile and doesn't save state. `import`
selects its sole profile by default, but a multi-profile export requires
`--profile-index N`. Indices are one-based source ordinals, not Azeron IDs. A
successful import saves the export and selection before it reports success.
Read the saved selection without supplying the input, release, or selector:

```sh
azerlay profiles show --json
```

`profiles show` doesn't save or repair state. It reconstructs a missing,
corrupt, or incompatible normalized cache in memory from the saved original.
If the saved index or original is corrupt, it returns a storage error and never
selects another source.

Saved imports live below `$XDG_DATA_HOME/azerlay`. If `XDG_DATA_HOME` is unset,
empty, or relative, Azerlay uses `$HOME/.local/share/azerlay`. Application
directories use mode `0700`; originals, caches, index, and lock use `0600`.
The store retains the exact input bytes under their SHA-256 hash, an authoritative
catalog and selected ordinal, plus complete bundle and `pN.json` profile caches.
Identical bytes imported through any admitted route share one saved source;
byte-different inputs remain distinct.

Use `--json` for one schema-versioned JSON object. Successful operations exit
0. Invalid input, normalization failures, and missing or invalid selections
exit 1. Invalid CLI arguments exit 2. Unknown bindings produce
`WARN_IMPORT_UNKNOWN_BINDINGS` warnings but don't make a successful operation
fail.

Storage failures use `ERR_PROFILE_STORAGE` at the `storage` stage. An empty
saved store uses `ERR_PROFILE_NOT_FOUND` at the `selection` stage. `profiles
show` syntax failures use `ERR_CLI_USAGE` at the `usage` stage. If reporting an
already committed import fails, the command exits with that output failure but
the saved import remains available to `profiles show`.

Reports include deliberately permitted metadata: root kind, raw export version,
profile name, input count, selection, and Unknown warning counts. They don't
include IDs, labels, bindings, macros, unknown fields, or other private export
content. The raw export version is reported metadata. It isn't the
`--software-release` attribution and doesn't establish Software support.

## Game profile label overrides

Game profiles can supply display labels without changing the actual Azeron
assignment. Put `.toml` files in `$XDG_CONFIG_HOME/azerlay/games/`. When
`XDG_CONFIG_HOME` is unset, empty, or relative, the directory is
`$HOME/.config/azerlay/games/`. The loader reads that directory without creating
it. For example, this is the tested `internal/gameprofile/testdata/sample.toml`:

```toml
schema_version = 1
id = "sample"
name = "Synthetic Example"

[controls]
"input:15:single" = "Primary use"
```

`schema_version = 1`, `id`, and `name` are required. `locale` is optional and
does not select a translation automatically. `[controls]` uses a positive
decimal input ID and the exact `single`, `long`, or `double` trigger. The filename
does not set the ID. Unknown fields, invalid types, and invalid keys reject the
complete file.

The former `[bindings]` key-to-action table is no longer supported and is
rejected as an unknown field. Use `[controls]` for explicit label overrides.

A user file with the same ID as a built-in profile replaces that entire profile,
including its name, locale, and control overrides. Duplicate IDs among user
files are invalid. Azerlay currently embeds only an empty `generic` profile.
The configuration default remains `profile.game = "bodycam"`; a missing game ID
provides no control overrides.

For each normalized binding, a non-blank physical-control override wins first;
otherwise the Azeron label is preserved, including empty or whitespace-only
labels. Empty labels stay empty unless explicitly overridden for that control
and trigger. Game actions are not inferred from assigned keys.
`BindingDisplay` remains a separate description of the actual assignment,
including for `Unknown` values. Compact mode displays the assignment when the
label is empty; normal and detailed modes show the assignment on a dedicated
key line.

To use this example, set `game = "sample"` in the `[profile]` section of
your main configuration. Run `azerlay reload` after editing overrides. Invalid
edits leave the previous catalog active.

## Device CLI

```sh
azerlay devices list
azerlay devices list --json
azerlay devices inspect
azerlay devices inspect /dev/hidrawN --json
azerlay devices inspect --help
```

Replace `/dev/hidrawN` with a current path from `devices list`. Hidraw paths
are temporary locators and can change after reconnecting. Without a path,
`inspect` includes relevant candidates and excluded siblings; with a path, it
examines only that node. An explicit path never bypasses device matching.

Support requires USB `16d0:12f7:0111`, interface 04 (`03/00/00`) and the
exact supported HID descriptor. Look for vendor usage page `0xff01`, usage
`0x0101` and unnumbered 64-byte reports in the inspection result.
Matching nodes are grouped by their current USB device parent. A qualifying
group remains visible when access is denied; a complete group means one
interface04 was admitted, independently of read access. Other releases and Cyborg variants are not qualified.

Exit `0` requires at least one admitted readable node and no error diagnostic;
exit `1` covers discovery, access, or output failure; invalid arguments exit
`2`. Warnings alone do not fail an otherwise successful scan. Text results and
warnings go to stdout, while errors go to stderr. `--json` emits one
newline-terminated schema-version-2 object on stdout, including for usage
errors, and retains partial results. The device report
contains `schema_version`, `command`, `ok`, `result` and `error`. When available,
`result` contains `groups`, `nodes` and `diagnostics` arrays. Otherwise it is
`null`. The first error diagnostic is also returned in `error`.

List output omits serial and detailed metadata. **Inspect output includes serial
values when available**, even without a path; review it before sharing. These
commands do not require a running instance or configuration and do not change
permissions. Doctor and the device commands only check metadata and access; the
raw-only runtime consumes reports and feeds last-observed physical-button state
to the overlay. Readable access does not confirm notification initialization.
See [device troubleshooting](#device-and-input-problems)
for stable diagnostic codes and the limits of access and uaccess packaging validation.

## Run and control CLI

Create a configuration file, for example `config.toml`, containing:

```toml
schema_version = 1
```

Start in a Wayland session with a valid `XDG_RUNTIME_DIR`:

```sh
azerlay run --config config.toml --foreground
```

Foreground execution is the default; omitting `--foreground` has the same effect.
Without `--config`, the [default configuration path](#file-location)
is used. Missing or invalid configuration is fatal; Azerlay does not create it.
Startup requires a reachable Wayland display and Layer Shell support before it
prints readiness. Display failure reports `ERR_RUNTIME_WAYLAND`; missing Layer
Shell reports `ERR_LAYER_SHELL_UNAVAILABLE`. GTK is restricted to Wayland.

`run` prints initial text status and stays running. With no active profile,
`status` reports `active_profile:null` and degraded reasons. For
`profile.source = "local"`, run `azerlay status`, check the configured
`profile.local_device`, `profile.local_profile_file`, and `profile.local_store_path`,
then restart `azerlay run`. For `auto` or `imported`, import a supported profile
and use `azerlay status` and `azerlay profiles select`.

`run` connects raw-only physical-button observations and the selected imported or
local profile to the overlay. Initial and reopened snapshots are unknown. An
undetected final lost release can leave the last observation stale, as described
in [Status](#status). Live analog and output-key state remain unsupported. See
[overlay appearance](#overlay-appearance).
A second `run` against a responsive instance
prints its status and exits 0 without loading the second invocation's config.

From another terminal, inspect status and stop the application:

```sh
azerlay status --json
azerlay quit
```

`quit`, SIGINT, and SIGTERM stop the foreground process with exit 0 after cleanup.
Startup, runtime cleanup, or output failures exit 1; invalid arguments exit 2.
`run` supports `--config PATH` (also `--config=PATH`), `--foreground`, and
`--help`, but not `--json`.

These commands require an already running control server:

```sh
azerlay show
azerlay hide
azerlay toggle
azerlay reload --json
azerlay status --json
azerlay profiles select -- "Bodycam"
azerlay quit
```

Every control command supports `--json` and `--help`; help does not connect.
`show`, `hide`, and `toggle` return the accepted requested visibility. GTK
applies that request asynchronously on its main thread, so the response does
not confirm that a surface has mapped. `status` keeps `visible` as the requested
value and includes an `overlay` object with the observed `mapped` and
`input_region_applied` booleans when the runtime overlay owner is available.
The latter means the empty input-region call was applied to the currently
mapped surface; it is not compositor acknowledgement or proof of pointer
routing. If the configured monitor is unavailable, the request remains true,
the surface stays hidden, and status reports an overlay diagnostic. Restore the
same monitor or hide the overlay, then check status again. Live input and
profile rendering are reflected in the overlay. A successful status response can still
describe degraded state.

Use matching client and server versions. Older clients may reject the
`overlay` field. If the overlay stays hidden, check the
[monitor and session settings](#overlay-and-session-problems).

`reload` acknowledges acceptance. Inspect `status` for the eventual configuration
result. With `auto` and `imported`, `profiles select` accepts an exact, unique
imported profile ID or name.
Its session-only selection survives configuration reloads and leaves persisted
selection unchanged; `profiles show` continues to show the saved selection.
The next controller initialization uses configuration and saved selection again.

When an ID or name matches multiple imports, selection fails without changing
the active profile. Successful manual selection in `auto` stops local watching
for this session. Use `--` before a selector starting with a dash.

Control commands use the same user's `$XDG_RUNTIME_DIR/azerlay/control.sock`.
Their JSON reports contain `schema_version`, `command`, `ok`, `result` and
`error`. Exit 0 means the request succeeded, even for a degraded status.
Operation or output failures exit 1 and usage errors exit 2. After a timeout
or output failure, inspect status before repeating a command like `toggle`.

### Reading live status

In `azerlay status --json`, inspect these fields under `result`.

| Field | Meaning |
| --- | --- |
| `visible`, `overlay` | Requested visibility and observed surface state |
| `active_profile` | Active source, reference, one-based ordinal and name, or `null` |
| `device` | Connected USB parent, or `null` |
| `event_rate`, `render_rate` | Accepted physical reports and actual GTK draws per second. Unmeasured values are `null`. |
| `dropped_count` | Detected invalidations, not an exact number of lost reports |
| `last_reload` | Requested and applied config generations, parse and watch failures |
| `degraded_reasons` | Diagnostics with a code, stage and reason |

Status may include profile names, identifiers and paths. Review reports before sharing.

## Doctor CLI

```sh
azerlay doctor
azerlay doctor --config config.toml --json
azerlay doctor --include-bindings --json
azerlay doctor --help
```

`--config=PATH` is also accepted. No positional arguments are allowed, and help
performs no checks. The configuration and selected profile are those that would
be used at the next start; a running process is optional. Live socket status is
reported separately, and a session-only profile selection does not replace the
configured profile in the report.

Text reports go to stdout; text syntax errors go to stderr. `--json` returns one
newline-terminated schema-versioned object, including for syntax errors, with
no stderr output when writing succeeds. The doctor report
contains `schema_version`, `command`, `exit_code`, ordered `checks` and optional
`profile_details`. Each check includes `category`, `code`, `summary`, a nullable
`target`, `remediation` and `severity`. The highest severity determines the
exit code. See [troubleshooting](#troubleshooting) for common codes.

| Exit | Meaning |
| --- | --- |
| `0` | No findings. |
| `1` | Warnings, including checks that are not implemented. |
| `2` | Diagnostic errors or invalid command arguments. |
| `3` | Internal diagnostic or output failure. |

A healthy current installation still returns `1` because library, Layer Shell
and monitor checks are not implemented. Doctor schema version 2 implements
`device-discovery`, `permissions` and `hidraw-capabilities` through passive
identity/access checks, without consuming reports. Missing devices and
unsupported descriptors are warnings; ambiguous selection, permission and
metadata failures are errors. Success does not confirm notification initialization.
Use the official software in SOFTWARE mode. The session check examines `WAYLAND_DISPLAY` only, not
compositor connectivity. If the default configuration is absent, `azerlay doctor --json`
returns `2` with `ERR_CONFIG_NOT_FOUND`; create a valid configuration containing
`schema_version = 1` before retrying.

Reports may include target paths. Labels and normalized bindings require this
invocation's `--include-bindings`; the persistent `diagnostics.include_bindings`
setting does not enable disclosure. Even with that flag, reports omit raw
exports, macros, profile IDs/names, storage hashes, and source-origin paths.
Doctor never repairs configuration or storage, creates a runtime lock, removes
a stale socket, or changes running visibility or selection.

## Troubleshooting

Start with `azerlay doctor --json` for next-start settings and
`azerlay status --json` for the running session. Check `degraded_reasons` even
if status succeeds. Remove private data before sharing any output.

### Device and input problems

Run `azerlay devices list` after reconnecting. Hidraw numbers can change.
With automatic reconnect enabled, Azerlay follows a unique serial or, when
one is unavailable, the same USB parent. Reopening clears all observations.
With `device.auto_reconnect = false`, restart after a disconnection. If the
device is readable but no highlights appear, confirm that the official
software is running in SOFTWARE mode. A missing final release can leave
a button highlighted until a new observation or invalidation.

| Code | Meaning and next step |
| --- | --- |
| `ERR_DEVICE_NOT_FOUND` | No qualifying node, or the requested path does not exist. Check the supported signature, connection, and current hidraw path. |
| `ERR_DEVICE_UNSUPPORTED` | Identity, interface, or report descriptor fall outside the researched contract. Check inspect metadata against the linked decision; a different name or path does not enable support. |
| `ERR_DEVICE_METADATA` | Required evidence could not be established, including malformed or contradictory metadata or failed identification queries. Check the connection and inspect the reported target. |
| `ERR_DEVICE_PERMISSION` | Metadata access or a qualifying node's read-only probe was denied. Follow the session and packaging checks below. |
| `ERR_DEVICE_DISCONNECTED` | A node disappeared during discovery. Reconnect and enumerate again. |
| `WARN_DEVICE_ROOT` | Access results describe root, not the ordinary user. Check access as the ordinary active-session user. This warning alone does not change the exit status. |
| `ERR_CLI_USAGE` | Invalid arguments. Use `azerlay devices --help` or the subcommand's `--help`. |
| `ERR_DEVICE_AMBIGUOUS` | Multiple matching devices or interfaces; resolve the selection rather than choosing the first. |
| `ERR_INPUT_READ` | Passive reading failed. Check the selected device and access; the manager retries. |
| `ERR_INPUT_EVENT` | Malformed physical report; state is unknown until later valid observations. |
| `ERR_INPUT_DROPPED` | Suspected counter discontinuity; older observations were invalidated. |

### Permission checks

Run as the ordinary user in the active local seat. Check
`loginctl show-session "$XDG_SESSION_ID" -p Active -p Seat` for `Active=yes`
and a local seat. Check the node ACL with `getfacl /dev/hidrawN` using the
current node. Verify the targeted `71-azerlay.rules` is installed as described
under [installation](#native-installation). Never grant all devices access,
run Azerlay as root or join the `input` group to work around a permission error.

Reconnect after fixing the session or rule. Alternatively, reapply the rule
only to an identified, supported interface 04 node. Replace the example path
with the one from discovery and check the inspection result before triggering.

```sh
node=/dev/hidrawN
azerlay devices inspect "$node"
if syspath=$(udevadm info --query=path --name="$node") && [ -n "$syspath" ]; then
  sudo udevadm control --reload-rules
  sudo udevadm trigger --action=change "/sys$syspath"
  sudo udevadm settle
fi
```

Run discovery again as the ordinary user. A successful open proves current
access only. Changing ACLs does not invalidate already-open descriptors.

### Profile problems

Check `azerlay profiles show --json` for the saved import and `azerlay status
--json` for the session. They can differ. Correct [profile settings](#profile)
and restart after changing the source or file selection.

| Diagnostic | Action |
| --- | --- |
| `ERR_IMPORT_UNSUPPORTED_VERSION` | Check the source software and the exact `--software-release 2.0.2` attribution. Do not relabel an export from another version. |
| `ERR_IMPORT_ENCODING`, `ERR_IMPORT_LZMA_CORRUPT`, `ERR_IMPORT_LENGTH_MISMATCH` | Verify the file is readable. Export the complete profile again if it was truncated or corrupted. |
| `ERR_IMPORT_LIMIT_EXCEEDED` | Export fewer profiles or reduce the input size. The source limit is 16 MiB and compressed data is limited to 8 MiB. |
| `ERR_PROFILE_NOT_FOUND`, `ERR_PROFILE_AMBIGUOUS` | Choose an existing unique imported ID or name. For a new import, select a valid one-based ordinal. |
| `ERR_PROFILE_STORAGE` | Preserve the original export. Check ownership and read access under the data directory before replacing anything. |
| `ERR_PROFILE_SOURCE_UNAVAILABLE` | Check the source and its selectors. Local-only sessions cannot select imports. |
| `ERR_PROFILE_LOCAL_READ` | Check the selected file is present, readable and stable. Save it again at the same path to retrigger watching. |
| `ERR_PROFILE_LOCAL_UNSUPPORTED` | Check for incomplete JSON or unsupported history. For unsupported formats, export from Software 2.0.2, import the export, switch to `imported`, remove the local pair and restart. |
| `ERR_PROFILE_LOCAL_WATCH` | Check the parent directory and restart to resume watching. |
| `ERR_PROFILE_LOCAL_STATE` | Check the private state directory (0700), file (0600) and separation from Azeron userData. |

### Overlay and session problems

| Diagnostic | Action |
| --- | --- |
| `ERR_CONFIG_NOT_FOUND`, `ERR_CONFIG_INVALID` | Check the [path and schema](#file-location). Create a missing file or fix the existing one. |
| `ERR_RUNTIME_WAYLAND` | Start in the active Wayland session. Verify `WAYLAND_DISPLAY` and `XDG_RUNTIME_DIR` and import the session environment for the user service. |
| `ERR_LAYER_SHELL_UNAVAILABLE` | Check the compositor supports Layer Shell and inspect `pacman -Q gtk4 gtk4-layer-shell`. |
| `OVERLAY_MONITOR_UNAVAILABLE` | Restore the selected monitor or change `overlay.monitor` to a unique connector and reload. |
| `ERR_OVERLAY_SURFACE`, `ERR_OVERLAY_INPUT_REGION`, `ERR_OVERLAY_PLACEMENT` | Correct the placement or session issue, request `show` again and check `overlay.mapped` and `overlay.input_region_applied`. |

Check `systemctl --user status azerlay.service` for missing libraries or an
incorrect executable path. The optional service retries failures every two
seconds. Stop it while correcting the configuration and start it again when
ready. See [autostart](#configuration-and-optional-autostart).

### Control socket problems

| Diagnostic | Next check | Expected result |
| --- | --- | --- |
| `WARN_CONTROL_NOT_RUNNING`, `WARN_CONTROL_STALE`, or `ERR_CONTROL_UNAVAILABLE` | Check `azerlay status --json` and whether the intended foreground process or user service is running. Start the intended instance with `azerlay run --foreground` when none is running. | A responsive instance returns status. Azerlay performs its own stale-socket recovery at startup; do not remove a socket by hand. |
| `ERR_CONTROL_RUNTIME` | Print `XDG_RUNTIME_DIR` and inspect its owner and mode with `stat -c '%U %a %n' "$XDG_RUNTIME_DIR"`. | The directory exists, belongs to the current user and is private. |
| `ERR_CONTROL_PERMISSION` | Compare the account running the client with the instance owner; use the same user and runtime directory. | The control connection is permitted without changing socket modes. |
| `ERR_CONTROL_TIMEOUT` | Read `azerlay status --json` before retrying the timed-out action. | Status shows whether the requested state has already changed. |
| `ERR_CONTROL_VERSION` | Use a client and server that speak protocol version 1; use matching Azerlay builds for the extended status fields. | The control request is accepted and `status --json` includes the expected fields. |

## Development

Start with `AGENTS.md` in a source checkout. Implementation boundaries and
verification commands live beside the code. Track open work in
[GitHub Issues](https://github.com/sh4869221b/azerlay/issues) and published
versions in [GitHub Releases](https://github.com/sh4869221b/azerlay/releases).

## License

Azerlay-owned source, documentation and original schematic assets are licensed
under the [MIT License](LICENSE). Third-party components retain their own terms;
see [third-party notices and source availability](THIRD_PARTY_NOTICES.md).
Release qualification includes [rights and privacy review](https://github.com/sh4869221b/azerlay/issues/154),
[artifact and dependency review](https://github.com/sh4869221b/azerlay/issues/155)
and [clean installation from a published build](https://github.com/sh4869221b/azerlay/issues/156).

## Trademark notice

Azerlay is an independent, unofficial project and is not affiliated with,
endorsed by, or sponsored by Azeron SIA. Azeron and Cyborg are trademarks
of their respective owner.
