#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "usage: $0 <backup.tar.gz> <restore_parent_dir>" >&2
  exit 1
fi

archive="$1"
restore_parent="$2"

mkdir -p "${restore_parent}"
tar -C "${restore_parent}" -xzf "${archive}"

echo "restored ${archive} into ${restore_parent}"
