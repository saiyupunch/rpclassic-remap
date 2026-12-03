SKIPUNZIP=0
SRC=/system/usr/keylayout/Generic.kl
DST_DIR=$MODPATH/system/usr/keylayout
DST=$DST_DIR/Vendor_2022_Product_3002.kl

[ -f "$SRC" ] || abort "! Generic.kl not found"
for L in '306[[:space:]]+BUTTON_C' '309[[:space:]]+BUTTON_Z' \
         '310[[:space:]]+BUTTON_L1' '311[[:space:]]+BUTTON_R1' \
         '312[[:space:]]+BUTTON_L2' '313[[:space:]]+BUTTON_R2'; do
  grep -qE "^key[[:space:]]+$L" "$SRC" || abort "! Expected line 'key $L' not found in Generic.kl"
done

mkdir -p "$DST_DIR"
# Button remaps, then drop original trigger-axis lines (0x09 GAS, 0x0a BRAKE)
sed -E \
  -e 's/^key([[:space:]]+)306([[:space:]]+)BUTTON_C/key\1306\2BUTTON_THUMBR/' \
  -e 's/^key([[:space:]]+)309([[:space:]]+)BUTTON_Z/key\1309\2BUTTON_THUMBL/' \
  -e 's/^key([[:space:]]+)310([[:space:]]+)BUTTON_L1/key\1310\2BUTTON_L2/' \
  -e 's/^key([[:space:]]+)312([[:space:]]+)BUTTON_L2/key\1312\2BUTTON_L1/' \
  -e 's/^key([[:space:]]+)311([[:space:]]+)BUTTON_R1/key\1311\2BUTTON_R2/' \
  -e 's/^key([[:space:]]+)313([[:space:]]+)BUTTON_R2/key\1313\2BUTTON_R1/' \
  -e '/^axis[[:space:]]+0x0*9([[:space:]]|$)/d' \
  -e '/^axis[[:space:]]+0x0*[aA]([[:space:]]|$)/d' \
  "$SRC" > "$DST"

# Sanity check: refuse to install a broken/empty layout
for L in 'BUTTON_THUMBR' 'BUTTON_THUMBL' 'key[[:space:]]+310[[:space:]]+BUTTON_L2' 'key[[:space:]]+312[[:space:]]+BUTTON_L1' 'BUTTON_A'; do
  grep -qE "$L" "$DST" || { rm -rf "$MODPATH/system"; abort "! Generated layout is incomplete ($L missing). Nothing installed."; }
done

# Physical L2/R2 also send an analog trigger axis. Move those to unused
# generic axes so apps don't still see the old L2/R2 as triggers.
cat >> "$DST" <<'KL'

# rpclassic remap: neutralise physical L2/R2 trigger axes
axis 0x09 GENERIC_15
axis 0x0a GENERIC_16
KL

ui_print "- C  -> R3       Z  -> L3"
ui_print "- L1 <-> L2      R1 <-> R2"
ui_print "- Written: Vendor_2022_Product_3002.kl"

set_perm_recursive "$MODPATH" 0 0 0755 0644
set_perm "$DST" 0 0 0644 u:object_r:system_file:s0
