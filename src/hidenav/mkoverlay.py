#!/usr/bin/env python3
"""Hand-build a minimal Android RRO overlay APK (binary manifest + resources.arsc).
Overrides framework dimen resources (by name) with 0dp."""
import struct, sys, zipfile

PKG = "com.syafiq.hidenav"
DIMENS = ["navigation_bar_height", "navigation_bar_height_landscape", "navigation_bar_width",
          "navigation_bar_frame_height", "navigation_bar_frame_height_landscape", "navigation_bar_frame_width"]

def u16s(s):  # UTF-16 pool string
    return struct.pack("<H", len(s)) + s.encode("utf-16-le") + b"\0\0"

def string_pool(strs):
    data = b"".join(u16s(s) for s in strs)
    offs, o = [], 0
    for s in strs:
        offs.append(o); o += 2 + 2 * len(s) + 2
    while len(data) % 4: data += b"\0"
    hdr = 28
    start = hdr + 4 * len(strs)
    size = start + len(data)
    return struct.pack("<HHIIIIII", 0x0001, hdr, size, len(strs), 0, 0, start if strs else 0, 0) + \
        b"".join(struct.pack("<I", x) for x in offs) + data

# ---------------- binary AndroidManifest.xml ----------------
A = {"hasCode": 0x0101000c, "priority": 0x0101001c, "targetPackage": 0x01010021,
     "minSdkVersion": 0x0101020c, "versionCode": 0x0101021b, "versionName": 0x0101021c,
     "targetSdkVersion": 0x01010270}
attr_names = list(A)  # res-mapped strings come first
others = ["android", "http://schemas.android.com/apk/res/android", "manifest", "package", PKG, "1.0",
          "uses-sdk", "overlay", "application"]
strs = attr_names + others
S = {s: i for i, s in enumerate(strs)}
NS = S["http://schemas.android.com/apk/res/android"]
NONE = 0xffffffff
T_STR, T_INT, T_BOOL = 0x03, 0x10, 0x12

def attr(name, typ, val, ns=NS):
    raw = S[val] if typ == T_STR else NONE
    data = S[val] if typ == T_STR else val
    return struct.pack("<IIIHBBI", ns, S[name], raw, 8, 0, typ, data)

def start_el(name, attrs):
    body = struct.pack("<IIHHHHHH", NONE, S[name], 20, 20, len(attrs), 0, 0, 0) + b"".join(attrs)
    return struct.pack("<HHIII", 0x0102, 16, 16 + len(body), 1, NONE) + body

def end_el(name):
    return struct.pack("<HHIIIII", 0x0103, 16, 24, 1, NONE, NONE, S[name])

nodes = b""
nodes += struct.pack("<HHIIIII", 0x0100, 16, 24, 1, NONE, S["android"], NS)
nodes += start_el("manifest", [attr("package", T_STR, PKG, ns=NONE),
                               attr("versionCode", T_INT, 1),
                               attr("versionName", T_STR, "1.0")])
nodes += start_el("uses-sdk", [attr("minSdkVersion", T_INT, 29), attr("targetSdkVersion", T_INT, 29)])
nodes += end_el("uses-sdk")
nodes += start_el("overlay", [attr("priority", T_INT, 9999), attr("targetPackage", T_STR, "android")])
nodes += end_el("overlay")
nodes += start_el("application", [attr("hasCode", T_BOOL, 0)])
nodes += end_el("application")
nodes += end_el("manifest")
nodes += struct.pack("<HHIIIII", 0x0101, 16, 24, 1, NONE, S["android"], NS)

sp = string_pool(strs)
rmap = struct.pack("<HHI", 0x0180, 8, 8 + 4 * len(attr_names)) + b"".join(struct.pack("<I", A[n]) for n in attr_names)
body = sp + rmap + nodes
manifest = struct.pack("<HHI", 0x0003, 8, 8 + len(body)) + body

# ---------------- resources.arsc ----------------
type_pool = string_pool(["dimen"])
key_pool = string_pool(DIMENS)
n = len(DIMENS)
spec = struct.pack("<HHIBBHI", 0x0202, 16, 16 + 4 * n, 1, 0, 0, n) + b"\0" * (4 * n)
config = struct.pack("<I", 64) + b"\0" * 60
thdr = 8 + 1 + 1 + 2 + 4 + 4 + 64
entries = b""
offsets = []
for i in range(n):
    offsets.append(len(entries))
    entries += struct.pack("<HHI", 8, 0, i) + struct.pack("<HBBI", 8, 0, 0x05, 0x00000001)  # 0dp
ent_start = thdr + 4 * n
tchunk = struct.pack("<HHIBBHII", 0x0201, thdr, ent_start + len(entries), 1, 0, 0, n, ent_start) + config + \
    b"".join(struct.pack("<I", o) for o in offsets) + entries
name16 = PKG.encode("utf-16-le").ljust(256, b"\0")
phdr = 288
pkg_body = type_pool + key_pool + spec + tchunk
pkg = struct.pack("<HHII", 0x0200, phdr, phdr + len(pkg_body), 0x7f) + name16 + \
    struct.pack("<IIIII", phdr, 1, phdr + len(type_pool), n, 0) + pkg_body
assert len(pkg) == phdr + len(pkg_body)
gpool = string_pool([])
tbody = gpool + pkg
arsc = struct.pack("<HHII", 0x0002, 12, 12 + len(tbody), 1) + tbody

out = sys.argv[1]
with zipfile.ZipFile(out, "w") as z:
    z.writestr(zipfile.ZipInfo("AndroidManifest.xml"), manifest, compress_type=zipfile.ZIP_DEFLATED)
    z.writestr(zipfile.ZipInfo("resources.arsc"), arsc, compress_type=zipfile.ZIP_STORED)
print("manifest", len(manifest), "arsc", len(arsc))
