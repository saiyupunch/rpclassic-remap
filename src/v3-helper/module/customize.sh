SKIPUNZIP=0
[ "$ARCH" = "arm64" ] || abort "! arm64 only (this device: $ARCH)"
[ -e /dev/uinput ] || ui_print "! Warning: /dev/uinput not found, helper may not start"
set_perm_recursive "$MODPATH" 0 0 0755 0644
set_perm "$MODPATH/rpremap" 0 0 0755
set_perm "$MODPATH/service.sh" 0 0 0755
set_perm "$MODPATH/action.sh" 0 0 0755
ui_print "- C->R3, Z->L3, L1<->L2, R1<->R2 (L2/R2 send digital + analog)"
ui_print "- Log: /data/local/tmp/rpremap.log"
ui_print "- Tap the module's Action button to pause/resume"
ui_print "- Original controller is hidden while the remap runs"
