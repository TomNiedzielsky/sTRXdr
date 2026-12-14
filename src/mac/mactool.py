#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-only
# Narzędzia budowy wersji macOS na Linuksie (bez Xcode, lipo, otool, hdiutil) – tylko biblioteka standardowa Pythona:
#   mactool.py lipo  WYJŚCIE slice1 slice2 …   – plik uniwersalny (fat) z binarek Mach-O
#   mactool.py icns  WYJŚCIE ikona-256.png      – ikona .icns (256×256 PNG, typ ic08)
#   mactool.py zip   WYJŚCIE.zip folder         – zip z zachowaniem praw wykonywania (folder.app → w zipie sTRXdr.app/…)
#   mactool.py info  plik [ciąg …]              – jak "lipo -info" + "otool -hlL": architektury, minimalny system,
#                                                  biblioteki, podpis kodu; liczba wystąpień ciągów (np. wersji programu)
import hashlib, os, struct, sys, zipfile

CPU = {0x01000007: "x86_64", 0x0100000C: "arm64"}
PLAT = {1: "macos", 2: "ios"}
FAT_MAGIC, MH_MAGIC_64 = 0xCAFEBABE, 0xFEEDFACF


def thin_header(b, off):
    magic, cpu, sub, ftype, ncmds = struct.unpack_from("<IiiII", b, off)
    if magic != MH_MAGIC_64:
        sys.exit("to nie jest Mach-O 64-bit")
    return cpu, sub, ftype, ncmds


def lipo(out, slices):
    data = [open(p, "rb").read() for p in slices]
    hdr = 8 + 20 * len(data)
    offs, pos = [], hdr
    for d in data:
        pos = (pos + 0x3FFF) & ~0x3FFF  # wyrównanie 2^14 (jak lipo dla arm64)
        offs.append(pos)
        pos += len(d)
    with open(out, "wb") as f:
        f.write(struct.pack(">II", FAT_MAGIC, len(data)))
        for d, o in zip(data, offs):
            cpu, sub, _, _ = thin_header(d, 0)
            f.write(struct.pack(">iiIII", cpu, sub, o, len(d), 14))
        for d, o in zip(data, offs):
            f.write(b"\0" * (o - f.tell()))
            f.write(d)
    os.chmod(out, 0o755)


def icns(out, png):
    b = open(png, "rb").read()
    if b[:8] != b"\x89PNG\r\n\x1a\n" or struct.unpack(">II", b[16:24]) != (256, 256):
        sys.exit("ikona musi być PNG 256×256")
    chunk = b"ic08" + struct.pack(">I", 8 + len(b)) + b
    open(out, "wb").write(b"icns" + struct.pack(">I", 8 + len(chunk)) + chunk)


def mkzip(out, folder):
    root = os.path.dirname(os.path.abspath(folder))
    with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
        for d, dirs, files in os.walk(folder):
            dirs.sort()
            for n in [""] + sorted(files):
                p = os.path.join(d, n) if n else d
                arc = os.path.relpath(p, root) + ("" if n else "/")
                zi = zipfile.ZipInfo(arc, (2026, 1, 1, 0, 0, 0))
                mode = 0o755 if (not n or os.access(p, os.X_OK)) else 0o644
                zi.external_attr = ((0o040000 if not n else 0o100000) | mode) << 16
                zi.compress_type = zipfile.ZIP_DEFLATED
                z.writestr(zi, b"" if not n else open(p, "rb").read())


def check_signature(b, base, dataoff, datasize):
    """Podpis ad hoc (CodeDirectory, SHA-256 stron) zgodny z zawartością warstwy – to, co sprawdza macOS na arm64."""
    sb = base + dataoff
    magic, _, count = struct.unpack_from(">III", b, sb)
    if magic != 0xFADE0CC0:
        return False
    for i in range(count):
        _, o = struct.unpack_from(">II", b, sb + 12 + 8 * i)
        cd = sb + o
        if struct.unpack_from(">I", b, cd)[0] != 0xFADE0C02:
            continue
        hashoff, _, _, ncode, limit = struct.unpack_from(">IIIII", b, cd + 16)
        hsize, htype, _, pshift = struct.unpack_from(">BBBB", b, cd + 36)
        if htype != 2 or hsize != 32 or limit != dataoff:
            return False
        page = 1 << pshift
        for n in range(ncode):
            h = b[cd + hashoff + 32 * n : cd + hashoff + 32 * (n + 1)]
            if hashlib.sha256(b[base + n * page : base + min((n + 1) * page, limit)]).digest() != h:
                return False
        return True
    return False


def describe(b, off, tag=""):
    cpu, sub, ftype, ncmds = thin_header(b, off)
    p, libs, sig, minos, plat = off + 32, [], False, None, None
    for _ in range(ncmds):
        cmd, size = struct.unpack_from("<II", b, p)
        if cmd in (0xC, 0x8000001C, 0x8000001F):  # LOAD_DYLIB, LOAD_WEAK_DYLIB, REEXPORT_DYLIB
            nameoff = struct.unpack_from("<I", b, p + 8)[0]
            libs.append(b[p + nameoff : p + size].split(b"\0")[0].decode())
        elif cmd == 0x1D:  # LC_CODE_SIGNATURE
            sig = check_signature(b, off, *struct.unpack_from("<II", b, p + 8))
        elif cmd == 0x32:  # LC_BUILD_VERSION
            plat, mo, _, _ = struct.unpack_from("<IIII", b, p + 8)
            minos = "%d.%d.%d" % (mo >> 16, (mo >> 8) & 255, mo & 255)
        p += size
    print("  %sarch=%s typ=%s system=%s minimum=%s podpis=%s" % (tag, CPU.get(cpu, hex(cpu)), ftype, PLAT.get(plat, plat), minos, "tak (hasze poprawne)" if sig else "NIE / niepoprawny"))
    for l in libs:
        print("      biblioteka:", l)
    return CPU.get(cpu), sig


def info(path, needles):
    b = open(path, "rb").read()
    print(path, len(b), "B")
    if struct.unpack_from(">I", b)[0] == FAT_MAGIC:
        n = struct.unpack_from(">I", b, 4)[0]
        print("  uniwersalny (fat), architektur:", n)
        for i in range(n):
            off = struct.unpack_from(">iiIII", b, 8 + 20 * i)[2]
            describe(b, off, "[%d] " % i)
    else:
        describe(b, 0)
    for s in needles:
        print("  ciąg %r: %d wystąpień" % (s, b.count(s.encode())))


if __name__ == "__main__":
    a = sys.argv[1:]
    if len(a) >= 3 and a[0] == "lipo":
        lipo(a[1], a[2:])
    elif len(a) == 3 and a[0] == "icns":
        icns(a[1], a[2])
    elif len(a) == 3 and a[0] == "zip":
        mkzip(a[1], a[2])
    elif len(a) >= 2 and a[0] == "info":
        info(a[1], a[2:])
    else:
        sys.exit(__doc__)
