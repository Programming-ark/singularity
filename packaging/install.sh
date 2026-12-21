#!/bin/sh
set -eu

source_dir=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
destination="$HOME/.local/bin"
mkdir -p "$destination"
binary="$source_dir/singularity"
if [ ! -f "$binary" ]; then
  binary="$source_dir/Singularity Setup.app/Contents/Resources/singularity"
fi
install -m 0755 "$binary" "$destination/singularity"
printf 'Installed %s\n' "$destination/singularity"
case ":$PATH:" in
  *":$destination:"*) ;;
  *) printf 'Add this line to your shell profile and reopen your terminal:\n  export PATH="$HOME/.local/bin:$PATH"\n' ;;
esac
printf 'Try: singularity --help\n'
