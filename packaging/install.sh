#!/bin/sh
set -eu

source_dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
destination="$HOME/.local/bin"
mkdir -p "$destination"
install -m 0755 "$source_dir/singularity" "$destination/singularity"
printf 'Installed %s\n' "$destination/singularity"
case ":$PATH:" in
  *":$destination:"*) ;;
  *) printf 'Add this line to your shell profile and reopen your terminal:\n  export PATH="$HOME/.local/bin:$PATH"\n' ;;
esac
printf 'Try: singularity --help\n'
