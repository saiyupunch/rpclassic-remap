import struct, zipfile, sys
z = zipfile.ZipFile(sys.argv[1])
def pool(b, off):
    t, hs, sz, cnt, sc, fl, ss, st = struct.unpack_from("<HHIIIIII", b, off)
    assert t == 1
    out = []
    for i in range(cnt):
        o = struct.unpack_from("<I", b, off + hs + 4 * i)[0]
        p = off + ss + o
        n = struct.unpack_from("<H", b, p)[0]
        out.append(b[p + 2:p + 2 + 2 * n].decode("utf-16-le"))
    return out, sz
m = z.read("AndroidManifest.xml")
t, hs, sz = struct.unpack_from("<HHI", m, 0); assert (t, sz) == (3, len(m))
strs, psz = pool(m, 8); off = 8 + psz
depth = 0
while off < len(m):
    t, hs, sz = struct.unpack_from("<HHI", m, off)
    if t == 0x180: ids = struct.unpack_from("<%dI" % ((sz - 8) // 4), m, off + 8); print("resmap", [hex(i) for i in ids])
    if t == 0x102:
        ns, name, ast, asz, cnt = struct.unpack_from("<IIHHH", m, off + 16)
        at = []
        for i in range(cnt):
            a = off + 16 + ast + i * asz
            ans, an, raw, vs, _, dt, d = struct.unpack_from("<IIIHBBI", m, a)
            at.append(f"{strs[an]}={strs[d] if dt == 3 else hex(d)}")
        print("  " * depth + "<" + strs[name], " ".join(at) + ">"); depth += 1
    if t == 0x103: depth -= 1
    off += sz
assert off == len(m)
r = z.read("resources.arsc")
t, hs, sz, pc = struct.unpack_from("<HHII", r, 0); assert sz == len(r)
_, gsz = pool(r, 12); p = 12 + gsz
t, hs, psz, pid = struct.unpack_from("<HHII", r, p)
ts, ks = struct.unpack_from("<I", r, p + 268)[0], struct.unpack_from("<I", r, p + 276)[0]
types, _ = pool(r, p + ts); keys, _ = pool(r, p + ks)
print("pkg id", hex(pid), "types", types)
o = p + hs
while o < p + psz:
    t, h, s = struct.unpack_from("<HHI", r, o)
    if t == 0x201:
        tid, _, _, cnt, es = struct.unpack_from("<BBHII", r, o + 8)
        for i in range(cnt):
            eo = struct.unpack_from("<I", r, o + h + 4 * i)[0]
            esz, fl, key, vsz, _, dt, d = struct.unpack_from("<HHIHBBI", r, o + es + eo)
            print(f"  {types[tid-1]}/{keys[key]} = type {hex(dt)} data {hex(d)}")
    o += s
assert o == p + psz == len(r)
print("OK")
