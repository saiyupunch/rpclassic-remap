#!/system/bin/sh
MODDIR=${0%/*}
LOG=/data/local/tmp/rpremap.log

until [ "$(getprop sys.boot_completed)" = "1" ]; do sleep 2; done
sleep 3

fails=0
while true; do
  if [ -f "$MODDIR/paused" ]; then sleep 2; continue; fi
  [ -f "$LOG" ] && [ "$(wc -c < "$LOG")" -gt 200000 ] && mv -f "$LOG" "$LOG.old"
  start=$(date +%s)
  "$MODDIR/rpremap" >> "$LOG" 2>&1 &
  echo $! > "$MODDIR/pid"
  wait $!
  rm -f "$MODDIR/pid"
  if [ $(( $(date +%s) - start )) -lt 10 ]; then fails=$((fails+1)); else fails=0; fi
  if [ $fails -ge 5 ]; then
    echo "service: helper failed 5 times quickly, giving up (original controller is active)" >> "$LOG"
    exit 0
  fi
  sleep 2
done
