#!/system/bin/sh
MODDIR=${0%/*}
LOG=/data/local/tmp/rpremap.log
STATE=/data/local/tmp/rpremap.node

# Recreate the original controller node if the helper died without restoring it.
restore_node() {
  [ -f "$STATE" ] || return 0
  read -r path maj min < "$STATE"
  if [ -n "$path" ] && [ ! -e "$path" ]; then
    mknod "$path" c "$maj" "$min" && chown root:input "$path" && chmod 660 "$path"
    chcon u:object_r:input_device:s0 "$path" 2>/dev/null
    echo "service: restored $path ($maj:$min)" >> "$LOG"
  fi
  rm -f "$STATE"
}

until [ "$(getprop sys.boot_completed)" = "1" ]; do sleep 2; done
sleep 3
restore_node

fails=0
while true; do
  if [ -f "$MODDIR/paused" ]; then restore_node; sleep 2; continue; fi
  [ -f "$LOG" ] && [ "$(wc -c < "$LOG")" -gt 200000 ] && mv -f "$LOG" "$LOG.old"
  start=$(date +%s)
  "$MODDIR/rpremap" >> "$LOG" 2>&1 &
  echo $! > "$MODDIR/pid"
  wait $!
  rm -f "$MODDIR/pid"
  restore_node
  if [ $(( $(date +%s) - start )) -lt 10 ]; then fails=$((fails+1)); else fails=0; fi
  if [ $fails -ge 5 ]; then
    echo "service: helper failed 5 times quickly, giving up (original controller is active)" >> "$LOG"
    exit 0
  fi
  sleep 2
done
