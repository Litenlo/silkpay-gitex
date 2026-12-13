"""Offline release checks for the HTML companions and optional Git source ZIP."""

import argparse
import json
from html.parser import HTMLParser
from pathlib import Path, PurePosixPath
from urllib.parse import urlsplit
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[1]
LIBRARY = ROOT / "report" / "library"


class Article(HTMLParser):
    """Check the markup emitted by the Markdown exporter before it reaches the reader."""

    elements = {
        "a",
        "blockquote",
        "br",
        "code",
        "em",
        "h1",
        "h2",
        "h3",
        "li",
        "ol",
        "p",
        "pre",
        "strong",
        "table",
        "tbody",
        "td",
        "th",
        "thead",
        "tr",
        "ul",
    }
    attributes = {"a": {"href", "rel", "target"}, "code": {"class"}}

    def __init__(self, path, ids):
        super().__init__()
        self.path = path
        self.ids = ids

    def handle_starttag(self, tag, attrs):
        values = dict(attrs)
        unexpected = values.keys() - self.attributes.get(tag, set())
        if tag not in self.elements or unexpected or len(values) != len(attrs):
            raise ValueError(f"{self.path} contains unexpected markup in {tag}")
        if tag != "a":
            return
        href = values.get("href") or ""
        if href.startswith("#file/") and href[6:] in self.ids:
            return
        url = urlsplit(href)
        if url.scheme != "https" or not url.hostname or url.username is not None:
            raise ValueError(f"{self.path} contains an unrecognized link")
        if (
            values.get("target") == "_blank"
            and "noopener" not in values.get("rel", "").split()
        ):
            raise ValueError(f"{self.path} opens an external window without noopener")


def check_articles():
    catalog = json.loads((LIBRARY / "catalog.json").read_text(encoding="utf-8"))
    ids = {item["id"] for item in catalog}
    articles = [item["file"] for item in catalog if item["id"].endswith(".md")]
    for name in articles:
        content = json.loads((LIBRARY / (name + ".json")).read_text(encoding="utf-8"))
        parser = Article(name, ids)
        parser.feed(content["body"])
        parser.close()
    print(f"Checked HTML and links in {len(articles)} articles")


def check_zip(path):
    """Catch local files and ambiguous paths before distributing a source archive."""
    private = {
        ".git",
        ".local",
        ".codex",
        ".gryphon",
        "center-jobs",
        "dist",
        "__pycache__",
    }
    seen = set()
    with ZipFile(path) as archive:
        for info in archive.infolist():
            name = info.filename
            parts = name.rstrip("/").lower().split("/")
            key = "/".join(parts)
            if (
                parts[0] != "silkpay"
                or any(p in {"", ".", ".."} for p in parts)
                or "\\" in name
                or ":" in name
                or key in seen
            ):
                raise ValueError(f"Unexpected or duplicate archive path {name}")
            seen.add(key)
            suffix = PurePosixPath(key).suffix
            if (
                private.intersection(parts)
                or parts[-1].startswith(".env")
                or suffix
                in {".db", ".exe", ".log", ".key", ".pem", ".p12", ".pfx", ".zip"}
                or suffix.startswith(".sqlite")
            ):
                raise ValueError(f"Review private or generated file {name}")
        bad = archive.testzip()
        if bad:
            raise ValueError(f"Corrupt archive member {bad}")
        for required in (
            "LICENSE",
            "NOTICE.md",
            "go.mod",
            "main.go",
            "site/index.gohtml",
            "site/task.gohtml",
            "report/translations.json",
            "report/library/catalog.json",
        ):
            archive.getinfo("silkpay/" + required)
        print(f"Checked {len(seen)} source ZIP entries including directories")


if __name__ == "__main__":
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("--source", type=Path, help="Optional path to git archive output")
    options = args.parse_args()
    check_articles()
    if options.source:
        check_zip(options.source)
