#!/system/bin/sh
MODDIR=${0%/*}
. "$MODDIR/common.sh"
if [ -f "$MODDIR/shown" ]; then
  rm -f "$MODDIR/shown"; cmd overlay enable "$OVL" >> "$LOG" 2>&1; echo "Navigation bar hidden"
else
  touch "$MODDIR/shown"; cmd overlay disable "$OVL" >> "$LOG" 2>&1; echo "Navigation bar shown"
fi
