"""Build the standalone browser edition at the site root or under a project path."""

import argparse
import base64
import hashlib
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import urllib.request
from urllib.parse import urlsplit
from zipfile import ZipFile, ZIP_DEFLATED
import json

PACKAGE = "https://registry.npmjs.org/sql.js/-/sql.js-1.17.0.tgz"
INTEGRITY = "HNdo5+2eSTEm7iLcfXUd2mjZX3Oe+5mJ0uDgIpirS7gSLHhZIw9kWDWxNcDVeFGEIBxJlkgo525g0CZJoH8GgA=="


def install_sqlite(dest, archive):
    if not archive.exists():
        urllib.request.urlretrieve(PACKAGE, archive)
    if (
        base64.b64encode(hashlib.sha512(archive.read_bytes()).digest()).decode()
        != INTEGRITY
    ):
        raise ValueError("sql.js integrity check failed")
    with tarfile.open(archive, "r:gz") as package:
        for name in ("LICENSE", "dist/sql-wasm.js", "dist/sql-wasm.wasm"):
            output = "sql.js-LICENSE.txt" if name == "LICENSE" else Path(name).name
            (dest / output).write_bytes(package.extractfile("package/" + name).read())


def bank(root, prefix, archive):
    dest = root / "runtime"
    dest.mkdir(exist_ok=True)
    install_sqlite(dest, archive)
    go = Path(subprocess.check_output(["go", "env", "GOROOT"], text=True).strip())
    shutil.copyfile(go / "lib/wasm/wasm_exec.js", dest / "wasm_exec.js")
    shutil.copyfile(go / "LICENSE", dest / "Go-LICENSE.txt")
    for name in ("worker.js", "browser.js"):
        shutil.copyfile(Path("pages") / name, dest / name)
    subprocess.run(
        [
            "go",
            "build",
            "-trimpath",
            "-buildvcs=false",
            "-ldflags=-s -w",
            "-o",
            str(dest / "bank.wasm"),
            ".",
        ],
        check=True,
        env={**os.environ, "GOOS": "js", "GOARCH": "wasm", "CGO_ENABLED": "0"},
    )
    for pattern in ("*.js", "*.css"):
        for file in Path(".").glob(pattern):
            shutil.copyfile(file, root / file)
    shutil.copytree("assets", root / "assets", dirs_exist_ok=True)
    html = Path("index.html").read_text(encoding="utf-8")
    html = html.replace(
        "<html ", f'<html data-base="{prefix}" data-runtime="browser" ', 1
    )
    html = html.replace(
        "<head>",
        '<head>\n  <meta name="robots" content="noindex">\n  <script defer src="/runtime/browser.js"></script>',
    )
    html = html.replace('method="post" action="/api/sign-in"', 'method="dialog"')
    html = re.sub(r'((?:src|href|srcset)="|, )/', lambda m: m[1] + prefix + "/", html)
    for name in ("bank", "tour"):
        (root / name).mkdir(exist_ok=True)
        (root / name / "index.html").write_text(html, encoding="utf-8")


def build():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("url", help="Public origin with an optional project path")
    parser.add_argument("directory", type=Path, help="Fresh build directory")
    parser.add_argument("--sqlite", type=Path, default=Path("dist/sql.js-1.17.0.tgz"))
    parser.add_argument(
        "--custom-domain",
        action="store_true",
        help="Publish the HTTPS hostname in the GitHub Pages CNAME file",
    )
    args = parser.parse_args()
    base = args.url.rstrip("/")
    url = urlsplit(base)
    if (
        url.scheme not in ("http", "https")
        or not url.netloc
        or not url.hostname
        or url.username is not None
        or url.query
        or url.fragment
        or not re.fullmatch(r"(/[\w-]+)*", url.path)
    ):
        raise ValueError("Invalid Pages URL")
    if args.custom_domain and (
        url.scheme != "https"
        or url.path
        or url.netloc != url.hostname
        or not re.fullmatch(r"[a-z0-9.-]+", url.hostname)
    ):
        raise ValueError("A custom domain requires the HTTPS site root")
    root = args.directory
    root.mkdir(exist_ok=True, parents=True)
    if (root / ".git").exists() or root.resolve() == Path.cwd():
        raise ValueError("Use a build directory outside the source tree")
    Path("dist").mkdir(exist_ok=True)
    if args.custom_domain:
        (root / "CNAME").write_text(url.hostname + "\n", encoding="ascii", newline="\n")
    elif (root / "CNAME").exists():
        raise ValueError("Use a fresh build directory without a previous CNAME")
    (root / ".nojekyll").touch()
    for name in ("LICENSE", "NOTICE.md"):
        shutil.copyfile(name, root / name)
    shutil.copytree(
        "report",
        root / "report",
        dirs_exist_ok=True,
        ignore=shutil.ignore_patterns("index.html"),
    )
    bank(root, url.path, args.sqlite)
    subprocess.run(["go", "run", ".", "export", base, str(root)], check=True)
    subprocess.run(
        [
            "git",
            "archive",
            "--format=zip",
            "--prefix=silkpay/",
            "--output=" + str(root / "silkpay.zip"),
            "HEAD",
        ],
        check=True,
    )
    files = json.loads(Path("report/library/catalog.json").read_text(encoding="utf-8"))
    with ZipFile(root / "documents.zip", "w", compression=ZIP_DEFLATED) as z:
        for row in files:
            name = row["id"] + (".txt" if row["file"].endswith(".txt") else "")
            z.write(Path("report/library") / row["file"], "silkpay-documents/" + name)


if __name__ == "__main__":
    build()
