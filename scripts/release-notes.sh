#!/usr/bin/env bash
set -euo pipefail

if (($# != 2)) || [[ -z "$2" ]]; then
  printf 'Usage: %s VERSION OUTPUT_FILE\n' "$0" >&2
  exit 2
fi

version=$1
if [[ ! "$version" =~ ^[0-9]+(\.[0-9]+)+(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$ ]]; then
  printf 'VERSION must be numeric and dotted, with an optional prerelease suffix.\n' >&2
  exit 2
fi

repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
shallow=$(git -C "$repo_root" rev-parse --is-shallow-repository)
if [[ $shallow == true ]]; then
  printf 'Release notes require full Git history and tags.\n' >&2
  exit 1
fi

# Exclude the candidate's own tag. The first release includes the full history.
range=HEAD
if previous=$(git -C "$repo_root" describe --tags --first-parent --abbrev=0 \
    --match 'v[0-9]*.[0-9]*' --match '[0-9]*.[0-9]*' HEAD^ 2>/dev/null); then
  range="refs/tags/$previous..HEAD"
fi
changes=$(git -C "$repo_root" log --first-parent --format='    %s' "$range" --)
output_file=$2
mkdir -p -- "$(dirname -- "$output_file")"

{
  printf '# Azerlay %s release candidate\n\n' "$version"
  printf 'This is a non-publishing candidate. It has not been signed or published.\n\n'
  printf '## Changes\n\n'
  printf '%s\n' "$changes"
  printf '\n## Compatibility and troubleshooting\n\n'
  printf 'See the Status and Troubleshooting sections of README.md in either archive.\n\n'
  printf '## Publication status\n\n'
  printf 'Before publication, review the candidate history, final archives, licenses, source and relinking materials, rights and privacy. Signing and publication require separate approval. Verify installation from the published artifacts in a clean environment.\n'
} > "$output_file"
