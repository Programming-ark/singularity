#!/usr/bin/env bash
# Run under xvfb-run so clicks and installation stay in an isolated session.
set -euo pipefail
archive=$(realpath "$1")
work=$(mktemp -d)
cd "$work"
tar -xzf "$archive"
export HOME="$work/desktop" FYNE_SCALE=1 LIBGL_ALWAYS_SOFTWARE=1
mkdir -p "$HOME"
./SingularitySetup &
pid=$!
# Wait for the window, then click the lower-right primary action at 1x scale.
window=$(timeout 20 xdotool search --sync --onlyvisible --name '^Singularity Setup$' | head -1)
click_primary() {
  xdotool mousemove --window "$window" 460 224 click 1
}
sleep 1
click_primary
target="$HOME/.local/bin/singularity"
for attempt in {1..100}; do
  if [[ -x "$target" ]]; then break; fi
  sleep 0.1
done
cmp "$target" singularity
"$target" --help | grep 'shell '
sleep 0.5
click_primary
wait "$pid"

HOME="$work/terminal" sh install.sh
cmp "$work/terminal/.local/bin/singularity" singularity
echo 'Desktop and terminal installs passed.'
