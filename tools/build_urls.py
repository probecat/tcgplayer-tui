#!/usr/bin/env python3
"""
Scrape docs.tcgplayer.com/reference sidebar and write discovered URLs to docs/urls.txt.
Usage: python3 tools/build_urls.py [-o PATH]
"""

import argparse
import os
import sys
import urllib.request
from html.parser import HTMLParser

START_URL = "https://docs.tcgplayer.com/reference"


class SidebarLinkParser(HTMLParser):
    def __init__(self):
        super().__init__()
        self.in_target = False
        self.target_tag = None
        self.depth = 0
        self.links = []

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if not self.in_target and attrs.get("id") == "reference-sidebar":
            self.in_target = True
            self.target_tag = tag
            self.depth = 1
            return
        if self.in_target:
            self.depth += 1
            if tag == "a" and "href" in attrs:
                self.links.append(attrs["href"])

    def handle_endtag(self, tag):
        if self.in_target:
            self.depth -= 1
            if self.depth <= 0:
                self.in_target = False


def fetch(url):
    req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
    with urllib.request.urlopen(req, timeout=30) as r:
        return r.read().decode("utf-8", errors="ignore")


def normalize_link(href):
    if not href:
        return None
    if href.startswith("http"):
        u = href
    elif href.startswith("/"):
        u = "https://docs.tcgplayer.com" + href
    else:
        u = "https://docs.tcgplayer.com/reference/" + href
    u = u.rstrip("/")
    if not u.endswith(".md"):
        u += ".md"
    return u


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("-o", "--output", help="Output file path (default: docs/urls.txt)")
    args = ap.parse_args()

    try:
        html = fetch(START_URL)
    except Exception as exc:
        print(f"ERROR: failed to fetch {START_URL}: {exc}", file=sys.stderr)
        sys.exit(1)

    parser = SidebarLinkParser()
    parser.feed(html)

    seen = set()
    out = []
    for href in parser.links:
        n = normalize_link(href)
        if not n or "/reference/" not in n or n in seen:
            continue
        seen.add(n)
        out.append(n)

    if not out:
        print("WARNING: no links discovered; check the site structure", file=sys.stderr)

    script_dir = os.path.dirname(os.path.abspath(__file__))
    docs_dir = os.path.abspath(os.path.join(script_dir, "..", "docs"))
    target = args.output if args.output else os.path.join(docs_dir, "urls.txt")

    os.makedirs(os.path.dirname(target) or ".", exist_ok=True)
    with open(target, "w", encoding="utf-8") as f:
        for u in out:
            f.write(u + "\n")

    print(f"Wrote {len(out)} urls to {target}")


if __name__ == "__main__":
    main()


if __name__ == "__main__":
    main()
