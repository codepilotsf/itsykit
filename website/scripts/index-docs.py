"""Regenerate the static docs search index from the public guide articles."""
import json
from html.parser import HTMLParser
from pathlib import Path


class ArticleIndex(HTMLParser):
    def __init__(self, url):
        super().__init__()
        self.url = url
        self.entries = []
        self.in_article = False
        self.heading = None
        self.fragment = ""
        self.by_url = {}
        self.current = None

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "article":
            self.in_article = "docs-content" in attrs.get("class", "").split()
        if not self.in_article:
            return
        if tag == "nav" and "guide-next" in attrs.get("class", "").split():  # The next-guide footer ends the article content.
            self.in_article = False
        elif tag == "section":
            self.fragment = attrs.get("id", "")
        elif tag in ("h1", "h2", "h3"):
            anchor = attrs.get("id", self.fragment)
            # Only create a result if the heading has its own destination.
            href = self.url + ("#" + anchor if anchor else "")
            if href not in self.by_url:
                self.by_url[href] = dict(url=href, title="", text=[])
                self.entries.append(self.by_url[href])
                self.heading = []
            self.current = self.by_url[href]

    def handle_data(self, data):
        if self.in_article and self.entries:
            if self.heading is not None:
                self.heading.append(data)
            else:
                self.current["text"].append(data)

    def handle_endtag(self, tag):
        if tag == "article":
            self.in_article = False
        elif self.in_article and self.heading is not None and tag in ("h1", "h2", "h3"):
            self.current["title"] = " ".join("".join(self.heading).split())
            self.heading = None


site = Path(__file__).resolve().parents[1] / "site"
index = []
for path in [site / "docs.html", *sorted((site / "docs").rglob("*.html"))]:
    parser = ArticleIndex("/" + path.relative_to(site).with_suffix("").as_posix())
    parser.feed(path.read_text())
    for entry in parser.entries:
        entry["guide"] = parser.entries[0]["title"]
        entry["text"] = " ".join(" ".join(entry["text"]).split())
        index.append(entry)

# Keep each section on one line for readable content diffs.
(site / "docs-search.json").write_text("[\n" + ",\n".join(
    json.dumps(entry, ensure_ascii=False) for entry in index
) + "\n]\n")
