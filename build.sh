#!/usr/bin/env bash
# See packaging/README.md for the native build requirements.
set -euo pipefail
cd "$(dirname "$0")"

python=python3
if ! command -v python3 >/dev/null || ! python3 -c 'import sys' 2>/dev/null; then
  python=python
fi
if ! "$python" -c 'import sys; sys.exit(sys.version_info < (3, 10))'; then
  echo 'Building Singularity requires Python 3.10 or newer.' >&2
  exit 1
fi

output=website/public/downloads
args=(packaging/build-installers.py)
for arg in "$@"; do
  case "$arg" in
    --packages-only) output=dist/packages ;;
    -h|--help)
      echo 'Usage: bash build.sh [--packages-only] [options]'
      echo '  --packages-only  Write dist/packages and skip the website'
      "$python" packaging/build-installers.py --help
      exit ;;
    *) args+=("$arg") ;;
  esac
done

"$python" "${args[@]}" --output "$output"
if [[ "$output" == website/public/downloads ]]; then
  cd website
  if [[ ! -d node_modules ]]; then npm ci; fi
  npm run build
fi
