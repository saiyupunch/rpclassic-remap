SKIPUNZIP=0
[ "$API" -ge 29 ] || abort "! Needs Android 10 or newer (this device: API $API)"
set_perm_recursive "$MODPATH" 0 0 0755 0644
for f in service.sh action.sh common.sh; do set_perm "$MODPATH/$f" 0 0 0755; done
ui_print "- Navigation bar will be hidden after reboot"
ui_print "- Tap the module's Action button to show/hide it"
ui_print "- Log: /data/local/tmp/hidenav.log"
