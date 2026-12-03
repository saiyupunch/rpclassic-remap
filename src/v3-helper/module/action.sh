#!/system/bin/sh
MODDIR=${0%/*}
if [ -f "$MODDIR/paused" ]; then
  rm -f "$MODDIR/paused"
  echo "Remap resumed (starts within ~2s)"
else
  touch "$MODDIR/paused"
  [ -f "$MODDIR/pid" ] && kill "$(cat "$MODDIR/pid")" 2>/dev/null
  echo "Remap paused: original controller active"
fi
