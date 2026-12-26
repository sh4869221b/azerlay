# Build, CI and distribution

Read the calling workflow with the script it invokes.
Keep [normal native CI](../.github/workflows/ci.yml) on the locked
[Nix environment](../flake.nix) and [latest Arch checks](../.github/workflows/arch-ci.yml)
independent. The [package checker](ci_check_packages.py)
checks test dependencies too. Its `--core-only` mode must run without GTK.
Keep the CGo-disabled core tests separate from race-enabled runs. Use
[test-wayland.sh](test-wayland.sh) for the isolated two-output native session.
Keep session-bus activation limited to AT-SPI. Desktop portals can crash
when the temporary compositor exits.
Run the full Arch checks daily and before release. A cache hit never skips a
quality check. The Ubuntu workflow in `tests/fixtures/` is historical test
input only.

## Rendering comparison

[mygo-probe](mygo-probe/) is a separate Go module so that the candidate
renderer and its dependencies stay out of the application build. Use the
same synthetic input for both paths. Keep Layer Shell checks before showing
any MyGo window. Compare against the root renderer samples and record
measurement conditions and limitations in #201. Keep application integration
and removal of old dependencies in #208.

## Dependencies

- Keep CI tool pins in [ci-tools.env](../.github/ci-tools.env) and the
  [Staticcheck module](ci-staticcheck/go.mod) separate from the application.
  Check the coupled SDK, Nix and Staticcheck constraints before changing pins.
- [go_notices.py](go_notices.py) derives the generated Go notices from the
  final application module using [reviewed policy](go-notice-policy.json).
  Preserve hand-written text and native notices. Keep trusted workflow code
  and policy separate from PR input in [Renovate updates](../.github/workflows/renovate-notices.yml).
- Run `python3 scripts/go_notices.py --check` for application module or notice
  changes. Use the affected [script tests](tests/) for tool changes.
  `bash scripts/ci-python-tests.sh` installs test-only dependencies in a
  temporary directory and runs Python discovery from the repository root.

## Release boundary

[package.sh](package.sh) stages the source and builds the Linux x86-64 binary
from that staged tree. Preserve the integration templates, license material
and notices. Keep [release-dry-run.sh](release-dry-run.sh) non-publishing.
It requires a clean checkout and an empty output directory outside the tree.
The [candidate workflow](../.github/workflows/release-dry-run.yml) takes a
version without a leading `v`. Keep source and binary inventories, SPDX and
license reports separate. Verify checksums and smoke-test as an ordinary user.

[Release notes](release-notes.sh) use the candidate's first-parent Git history
after the preceding version tag, or all first-parent commits for the initial
release. Use a full checkout with tags. Review the generated candidate notes
before preparing the public GitHub Release.

[Pre-release validation](../.github/workflows/release-validation.yml) checks
the exact candidate on Arch and requires issues #18 and #39 closed as completed.
Review the actual artifacts, third-party terms, source and relinking materials,
asset rights, trademark wording, privacy and repository history before public
distribution. Keep signing and publication separate from validation. Public
installation claims require a published artifact and clean-install evidence.
Track rights and privacy in #154, artifact qualification in #155 and installation
in #156. Keep the unfinished desktop template out of the applications directory.
Preserve `LICENSE`, `NOTICE`, `THIRD_PARTY_NOTICES.md` and `LICENSES/` in both
archives and the Arch package. Reconcile shipped Go and native components
with each artifact's SBOM and license report. Check gotk4 file-level exceptions,
MPL source availability and LGPL replacement or relinking for the actual build.
Reassess these conditions if packaging starts bundling or statically linking
native libraries. Keep unresolved items visible.
