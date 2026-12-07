#!/usr/bin/env python3
from __future__ import annotations

import gzip
import io
import os
import subprocess
import sys
import tarfile
import tempfile

TARGET_ARCH = {
    "x86-64": "x86_64",
    "armsr-armv8": "aarch64_generic",
    "mediatek-filogic": "aarch64_cortex-a53",
    "rockchip-armv8": "aarch64_generic",
    "bcm27xx-bcm2711": "aarch64_cortex-a72",
    "qualcommax-ipq807x": "aarch64_cortex-a53",
    "ramips-mt7621": "mipsel_24kc",
    "ath79-generic": "mips_24kc",
}

PKG_NAME = "lanrelay"
PKG_VERSION = "1.0.0-r1"

POSTINST = """#!/bin/sh
[ -n "${IPKG_INSTROOT}" ] && exit 0
rm -rf /tmp/luci-indexcache* /tmp/luci-modulecache/* /tmp/cache/istore/installed.json
[ -d /usr/lib/opkg/meta ] && touch /usr/lib/opkg/meta
[ -d /lib/apk/meta ] && touch /lib/apk/meta
[ -x /etc/init.d/rpcd ] && /etc/init.d/rpcd reload >/dev/null 2>&1 || true
[ -x /etc/init.d/lanrelay ] && /etc/init.d/lanrelay enable >/dev/null 2>&1 || true
[ -x /etc/init.d/lanrelay ] && /etc/init.d/lanrelay restart >/dev/null 2>&1 || true
exit 0
"""

PRERM = """#!/bin/sh
[ -n "${IPKG_INSTROOT}" ] && exit 0
[ -x /etc/init.d/lanrelay ] && /etc/init.d/lanrelay stop >/dev/null 2>&1 || true
[ -x /etc/init.d/lanrelay ] && /etc/init.d/lanrelay disable >/dev/null 2>&1 || true
exit 0
"""

POSTRM = """#!/bin/sh
[ -n "${IPKG_INSTROOT}" ] && exit 0
rm -rf /tmp/luci-indexcache* /tmp/luci-modulecache/* /tmp/cache/istore/installed.json
[ -d /usr/lib/opkg/meta ] && touch /usr/lib/opkg/meta
[ -d /lib/apk/meta ] && touch /lib/apk/meta
[ -x /etc/init.d/rpcd ] && /etc/init.d/rpcd reload >/dev/null 2>&1 || true
exit 0
"""


def add_dir(tf: tarfile.TarFile, path: str) -> None:
    info = tarfile.TarInfo(path)
    info.type = tarfile.DIRTYPE
    info.mode = 0o755
    info.uid = 0
    info.gid = 0
    info.uname = "root"
    info.gname = "root"
    info.mtime = 0
    tf.addfile(info)


def add_bytes(tf: tarfile.TarFile, path: str, data: bytes, mode: int) -> None:
    info = tarfile.TarInfo(path)
    info.type = tarfile.REGTYPE
    info.mode = mode
    info.size = len(data)
    info.uid = 0
    info.gid = 0
    info.uname = "root"
    info.gname = "root"
    info.mtime = 0
    tf.addfile(info, io.BytesIO(data))


def build_targz(entries: list[tuple[str, bytes | None, int]]) -> bytes:
    buf = io.BytesIO()
    with gzip.GzipFile(fileobj=buf, mode="wb", mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w", format=tarfile.GNU_FORMAT) as tf:
            for path, data, mode in entries:
                if data is None:
                    add_dir(tf, path)
                else:
                    add_bytes(tf, path, data, mode)
    return buf.getvalue()


def main() -> int:
    if len(sys.argv) != 3:
        sys.stderr.write(f"Usage: {sys.argv[0]} precompiled-linux-agent output-directory\n")
        return 2

    agent_bin = sys.argv[1]
    out_dir = sys.argv[2]
    version = os.environ.get("LANRELAY_PACKAGE_VERSION", "")
    target = os.environ.get("LANRELAY_PACKAGE_TARGET", "")

    if version != "24.10":
        sys.stderr.write("Direct IPK packager only supports OpenWrt 24.10\n")
        return 2
    arch = TARGET_ARCH.get(target)
    if not arch:
        sys.stderr.write(f"Unsupported OpenWrt target: {target}\n")
        return 2
    if not os.path.isfile(agent_bin):
        sys.stderr.write(f"Agent binary not found: {agent_bin}\n")
        return 2

    root = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
    files_dir = os.path.join(root, "packaging", "openwrt", "files")

    with tempfile.TemporaryDirectory() as tmp:
        bootstrap_path = os.path.join(tmp, "bootstrap.json")
        subprocess.run(
            [sys.executable, os.path.join(root, "scripts", "package-bootstrap.py"), bootstrap_path],
            check=True,
        )
        with open(bootstrap_path, "rb") as f:
            bootstrap_bytes = f.read()

    def read_file(name: str) -> bytes:
        with open(os.path.join(files_dir, name), "rb") as f:
            return f.read()

    with open(agent_bin, "rb") as f:
        agent_bytes = f.read()

    data_entries: list[tuple[str, bytes | None, int]] = [
        ("./", None, 0o755),
        ("./etc/", None, 0o755),
        ("./etc/init.d/", None, 0o755),
        ("./etc/init.d/lanrelay", read_file("lanrelay.init"), 0o755),
        ("./etc/lanrelay/", None, 0o755),
        ("./etc/lanrelay/bootstrap.json", bootstrap_bytes, 0o644),
        ("./usr/", None, 0o755),
        ("./usr/bin/", None, 0o755),
        ("./usr/bin/lanrelay", agent_bytes, 0o755),
        ("./usr/lib/", None, 0o755),
        ("./usr/lib/opkg/", None, 0o755),
        ("./usr/lib/opkg/meta/", None, 0o755),
        ("./usr/lib/opkg/meta/tunnelmx.json", read_file("tunnelmx.json"), 0o644),
        ("./usr/libexec/", None, 0o755),
        ("./usr/libexec/tunnelmx-status", read_file("tunnelmx-status.sh"), 0o755),
        ("./usr/share/", None, 0o755),
        ("./usr/share/luci/", None, 0o755),
        ("./usr/share/luci/menu.d/", None, 0o755),
        ("./usr/share/luci/menu.d/luci-app-tunnelmx.json", read_file("luci-menu.json"), 0o644),
        ("./usr/share/rpcd/", None, 0o755),
        ("./usr/share/rpcd/acl.d/", None, 0o755),
        ("./usr/share/rpcd/acl.d/luci-app-tunnelmx.json", read_file("luci-acl.json"), 0o644),
        ("./www/", None, 0o755),
        ("./www/luci-static/", None, 0o755),
        ("./www/luci-static/resources/", None, 0o755),
        ("./www/luci-static/resources/app-icons/", None, 0o755),
        ("./www/luci-static/resources/app-icons/tunnelmx.png", read_file("tunnelmx.png"), 0o644),
        ("./www/luci-static/resources/view/", None, 0o755),
        ("./www/luci-static/resources/view/tunnelmx/", None, 0o755),
        ("./www/luci-static/resources/view/tunnelmx/status.js", read_file("luci-view-status.js"), 0o644),
    ]
    data_tgz = build_targz(data_entries)

    control_text = (
        f"Package: {PKG_NAME}\n"
        f"Version: {PKG_VERSION}\n"
        f"Source: package/{PKG_NAME}\n"
        f"Section: net\n"
        f"Architecture: {arch}\n"
        f"Installed-Size: {len(data_tgz)}\n"
        f"Description:  TunnelMX tunnel agent\n"
    ).encode("utf-8")

    control_entries: list[tuple[str, bytes | None, int]] = [
        ("./", None, 0o755),
        ("./control", control_text, 0o644),
        ("./conffiles", b"/etc/lanrelay/agent.json\n", 0o644),
        ("./postinst", POSTINST.encode("utf-8"), 0o755),
        ("./prerm", PRERM.encode("utf-8"), 0o755),
        ("./postrm", POSTRM.encode("utf-8"), 0o755),
    ]
    control_tgz = build_targz(control_entries)

    ipk_bytes = build_targz([
        ("./debian-binary", b"2.0\n", 0o644),
        ("./data.tar.gz", data_tgz, 0o644),
        ("./control.tar.gz", control_tgz, 0o644),
    ])

    os.makedirs(out_dir, exist_ok=True)
    out_path = os.path.join(out_dir, f"TunnelMX-{target}.ipk")
    with open(out_path, "wb") as f:
        f.write(ipk_bytes)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
