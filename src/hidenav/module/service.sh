#!/system/bin/sh
MODDIR=${0%/*}
. "$MODDIR/common.sh"
until [ "$(getprop sys.boot_completed)" = "1" ]; do sleep 2; done
sleep 2
{
  echo "--- boot $(date)"
  # clean up the v1 shell overlays if any exist
  for o in $(cmd overlay list 2>/dev/null | grep -o 'com.android.shell:hidenav_[a-z_]*'); do cmd overlay disable "$o"; done
  if [ -f "$MODDIR/shown" ]; then cmd overlay disable "$OVL"; else cmd overlay enable "$OVL"; fi
  cmd overlay list android | grep -i hidenav
} >> "$LOG" 2>&1
