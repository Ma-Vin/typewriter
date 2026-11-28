#!/usr/bin/env bash
set -euo pipefail

release_version=${1:?Usage: generate-release-notes.sh VERSION_NAME}
if [[ ! "$release_version" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
  printf 'Invalid release version: %s\n' "$release_version" >&2
  exit 1
fi
release_major=${BASH_REMATCH[1]}
release_minor=${BASH_REMATCH[2]}
release_patch=${BASH_REMATCH[3]}

version_is_greater() {
  local left_major=$1 left_minor=$2 left_patch=$3
  local right_major=$4 right_minor=$5 right_patch=$6

  if ((10#$left_major != 10#$right_major)); then
    ((10#$left_major > 10#$right_major))
  elif ((10#$left_minor != 10#$right_minor)); then
    ((10#$left_minor > 10#$right_minor))
  else
    ((10#$left_patch > 10#$right_patch))
  fi
}

same_minor_tag=
same_minor_patch=-1
same_major_tag=
same_major_minor=-1
same_major_patch=-1
lower_major_tag=
lower_major=-1
lower_major_minor=-1
lower_major_patch=-1

while IFS= read -r tag; do
  if [[ ! "$tag" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
    continue
  fi
  tag_major=${BASH_REMATCH[1]}
  tag_minor=${BASH_REMATCH[2]}
  tag_patch=${BASH_REMATCH[3]}

  if ((10#$tag_major == 10#$release_major && 10#$tag_minor == 10#$release_minor && 10#$tag_patch < 10#$release_patch)); then
    if [[ -z "$same_minor_tag" ]] || ((10#$tag_patch > 10#$same_minor_patch)); then
      same_minor_tag=$tag
      same_minor_patch=$tag_patch
    fi
  elif ((10#$tag_major == 10#$release_major && 10#$tag_minor < 10#$release_minor)); then
    if [[ -z "$same_major_tag" ]] || version_is_greater "$tag_major" "$tag_minor" "$tag_patch" "$release_major" "$same_major_minor" "$same_major_patch"; then
      same_major_tag=$tag
      same_major_minor=$tag_minor
      same_major_patch=$tag_patch
    fi
  elif ((10#$tag_major < 10#$release_major)); then
    if [[ -z "$lower_major_tag" ]] || version_is_greater "$tag_major" "$tag_minor" "$tag_patch" "$lower_major" "$lower_major_minor" "$lower_major_patch"; then
      lower_major_tag=$tag
      lower_major=$tag_major
      lower_major_minor=$tag_minor
      lower_major_patch=$tag_patch
    fi
  fi
done < <(git tag --list 'v[0-9]*')

previous_tag=${same_minor_tag:-${same_major_tag:-$lower_major_tag}}
if [[ -z "$previous_tag" ]]; then
  printf 'No previous version tag found for %s.\n' "$release_version" >&2
  exit 1
fi

commits=$(git log --format=%s --reverse "${previous_tag}..HEAD")

features=$(printf '%s\n' "$commits" | grep -E '^feat(\([^)]*\))?!?:' || true)
fixes=$(printf '%s\n' "$commits" | grep -E '^fix(\([^)]*\))?!?:' || true)

if [[ -z "$features" && -z "$fixes" ]]; then
  printf 'No features or fixes since %s.\n' "$previous_tag"
  exit 0
fi

printf 'Changes since %s.\n' "$previous_tag"

if [[ -n "$features" ]]; then
  printf '\n## Features:\n\n%s\n' "$(printf '%s\n' "$features" | sed 's/^/- /')"
fi

if [[ -n "$fixes" ]]; then
  printf '\n## Fixes:\n\n%s\n' "$(printf '%s\n' "$fixes" | sed 's/^/- /')"
fi
