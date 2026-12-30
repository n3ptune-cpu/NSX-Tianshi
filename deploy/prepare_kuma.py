"""Offline-only. Run python3 prepare_kuma.py INVENTORY NEW_PRIVATE_DIRECTORY."""
import argparse
import hashlib
import ipaddress
from collections import Counter
from html import escape
import json
import os
from pathlib import Path
import re
import sys


def require(ok):
    if not ok:
        raise ValueError("Invalid inventory")


def read(folder, *, with_web=False):
    def get(name):
        p = folder / name
        require(not p.is_symlink() and p.is_file())
        with p.open('rb') as f:
            data = f.read(4194305)
        require(len(data) <= 4194304)
        return data

    hashes = {}
    for line in get("SHA256SUMS").decode().splitlines():
        digest, name = line.split("  ", 1)
        require(name not in hashes)
        hashes[name] = digest

    def rows(name, size, key=0):
        name += ".tsv"
        data = get(name)
        require(hashlib.sha256(data).hexdigest() == hashes[name])
        result = {}
        for line in data.decode().split("\n"):
            if not line:
                continue
            fields = line.split("\t")
            require(len(fields) == size)
            ident = fields[key]
            require(re.fullmatch("[1-9][0-9]*", ident) and ident not in result)
            result[ident] = fields
        return result

    pages = rows("pages", 3)
    groups = rows("groups", 3, 1)
    monitors = rows("monitors", 9)
    settings = rows("monitor-settings", 16)
    web = rows("web-targets", 5)
    require(monitors.keys() == settings.keys())
    require(set(web) == {i for i, s in settings.items() if s[1] in ("http", "keyword")})
    require(all(g[0] in pages for g in groups.values()))
    for table, field in ((pages, 1), (groups, 2), (monitors, 1)):
        for row in table.values():
            # MariaDB batch output escapes control characters and backslashes.
            row[field] = " ".join(re.sub(r"\\([nrt\\])",
                lambda m: chr(92) if m[1] == chr(92) else " ", row[field]).split())
    review = []
    for i, m in monitors.items():
        s = settings[i]
        kind, parent = s[1:3]
        require(kind == m[2] and m[5:7] == s[3:5])
        require((m[7:9] == ["0", "0"]) or
                (m[8] in groups and groups[m[8]][0] == m[7]))
        chain = []
        while parent != "0":
            require(parent not in chain and parent != i and parent in settings
                    and settings[parent][1] == "group")
            chain.append(parent)
            parent = settings[parent][2]
        flags = []
        for n, label in [(9, "TLS checks disabled"), (10, "Inverted result"),
                         (13, "Inverted keyword"), (14, "Custom request"),
                         (15, "Sensitive URL")]:
            if n == 9 and (i not in web or web[i][1] != "https"):
                continue
            if n == 13 and kind != "keyword":
                continue
            if s[n] != "0":
                flags.append(label)
        if i in web:
            w = web[i]
            if w[1] == "held" or w[1] != s[7] or w[4] != "0":
                flags.append("Review original URL locally")
            if s[8] != "GET":
                flags.append("Review HTTP method")
            flags.append("Confirm status codes and redirects")
            if kind == "keyword":
                flags.append("Re-enter keyword privately")
        elif kind == "dns":
            flags.append("DNS A needs A-record support" if s[12] == "A" else "Check resolver and record type")
        elif kind not in ("ping", "port", "group"):
            flags.append("Unsupported type")
        if m[8] == "0":
            flags.append("Private parent" if kind == "group" else "Unassigned · hold")
        review.append(dict(id=i, kind=kind, parents=chain, page=m[7], group=m[8],
                           interval=s[3], retries=s[4], retry_interval=s[5], timeout=s[6], flags=flags))
    data = pages, groups, monitors, review
    return (data, web) if with_web else data


def select(data, scopes):
    pages, groups, monitors, review = data
    roots = {}
    owners = set()
    for scope in scopes:
        pid, root = scope.split(":")
        require(pid in pages and root in monitors and monitors[root][2] == "group")
        require(pid not in owners and root not in roots)
        roots[root] = pid
        owners.add(pid)
    require(roots)
    kept = []
    for row in review:
        root = row["parents"][-1] if row["parents"] else row["id"]
        owner = roots.get(root)
        # Cross-page links must be resolved explicitly. Never pull in a sibling tenant.
        if row["page"] in owners or owner:
            require(owner and row["page"] in ("0", owner))
            kept.append(row)
    ids = {row["id"] for row in kept}
    require(roots.keys() <= ids)
    return ({i: p for i, p in pages.items() if i in owners},
            {i: g for i, g in groups.items() if g[0] in owners},
            {i: m for i, m in monitors.items() if i in ids}, kept)


def draft(pages, groups, monitors, review):
    # Not a live configuration. No routes, grants, registry targets or public labels.
    return dict(format="tianshi-kuma-review-v1",
                pages=[dict(id=i, name=p[1], enabled=False, alerts=False)
                       for i, p in pages.items()],
                display_groups=[dict(id=i, page=g[0], name=g[2]) for i, g in groups.items()],
                entries=[dict(r, name=monitors[r["id"]][1], paused=True,
                              published=False, approved=False) for r in review])


def render(pages, groups, monitors, review):
    parts = ['''<!doctype html><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">
<title>Kuma migration review</title>
<style>
*{box-sizing:border-box}body{background:#0b1120;color:#edf3ff;font:15px/1.5 system-ui;margin:4vw auto;padding:0 4vw;max-width:1160px;overflow-wrap:anywhere}
small,p{color:#b4c6df}header{color:#85e6ce;letter-spacing:.13em;font-weight:650}
details{margin:12px 0;border:1px solid #33425e;background:#111b30;border-radius:12px;padding:16px}
summary{cursor:pointer;font-size:18px;font-weight:600}h3{color:#aac9ff}
article{border-top:1px solid #30405b;padding:12px 0;display:grid;grid-template-columns:2fr 1fr 2fr;gap:12px}
span{color:#ffd39e}small{display:block}@media(max-width:680px){article{grid-template-columns:1fr;gap:4px}}
</style><header>TIANSHI / OFFLINE REVIEW</header><h1>Kuma migration</h1>
<p>Private labels · No checks running · Nothing published. Targets and secrets are omitted. Confirm all destinations separately.</p>''']
    containers = sum(r["kind"] == "group" for r in review)
    parts.append(f'<h2>{len(pages)} pages · {len(groups)} display groups · {len(review)-containers} checks · {containers} monitor groups</h2>')
    # Count descendants by source ID. Matching names on different pages are unrelated.
    if containers:
        parts.append("<details><summary>Monitor group hierarchy</summary>")
        for row in review:
            if row["kind"] != "group":
                continue
            ident = row["id"]
            trail = [*reversed(row["parents"]), ident]
            label = " / ".join(escape(monitors[k][1]) for k in trail)
            children = [r for r in review if r["kind"] != "group" and ident in r["parents"]]
            direct = sum(r["parents"][0] == ident for r in children)
            held = sum(r["page"] == "0" for r in children)
            parts.append(f"<article><div>{label}</div><div>{direct} direct · {len(children)} total</div><small>{held} unassigned</small></article>")
        parts.append("</details>")
    for pid, page in [*pages.items(), ("0", ["0","Unassigned","0"])]:
        members = [r for r in review if r["page"] == pid]
        parts.append(f'<details open><summary>{escape(page[1])} · {len(members)} entries</summary>')
        for gp, gid, label in (groups.values() if pid != "0" else [("0","0","No display group")]):
            if gp != pid:
                continue
            items = [r for r in members if r["group"] == gid]
            parts.append(f'<h3>{escape(label)} · {len(items)}</h3>')
            for r in items:
                i = r["id"]
                trail = " / ".join(escape(monitors[k][1]) for k in reversed(r["parents"]))
                timing = "Container" if r["kind"] == "group" else escape(r["interval"]+"s · retries "+r["retries"])
                parts.append(f'<article><div><small>{trail}</small>#{i} {escape(monitors[i][1])}</div>'
                             f'<div>{escape(r["kind"])}<small>{timing}</small></div>'
                             f'<span>{" · ".join(r["flags"]) or "Review"}</span></article>')
        parts.append("</details>")
    return "".join(parts)


def destination_review(source, target, scopes, holds, digest):
    data, web = read(source, with_web=True)
    selected = select(data, scopes)
    doc = draft(*selected)
    require(hashlib.sha256(json.dumps(doc, indent=2).encode()).hexdigest() == digest)
    require(set(holds) <= {e["id"] for e in doc["entries"] if e["kind"] != "group"})
    items = []
    counts = Counter()
    for e in doc["entries"]:
        i, kind = e["id"], e["kind"]
        if kind == "group":
            continue
        flags = {"ping": [], "port": [], "http": ["Confirm status codes and redirects"],
                 "dns": ["DNS A needs A-record support"]}
        if (i in holds or e["page"] == "0" or not e["parents"] or flags.get(kind) != e["flags"]
                or e["interval"] not in ("30", "60") or e["retries"] not in "0 1 2 3 4".split()
                or (e["retries"] != "0" and e["retry_interval"] != e["interval"])):
            counts["held"] += 1
            continue
        host, port = selected[2][i][3:5]
        item = dict(id="kuma-check-"+i, kind=kind, approved=False, timeout=e["timeout"],
                    pin=None, review=["ownership", "destination", "timing"])
        if kind == "http":
            _, scheme, host, port, _ = web[i]
            require(scheme in ("http", "https"))
            item.update(scheme=scheme, path=None, statuses=None, redirect=None)
            item["review"].extend(["path", "status codes", "redirect policy"])
        if kind == "dns":
            item.update(record="A", resolver=None)
            item["review"].extend(["query name", "resolver and port"])
        if kind in ("port", "http"):
            valid = re.fullmatch(r"[1-9][0-9]{0,4}", port) and int(port) <= 65535
            item["port"] = int(port) if valid else None
            if not valid:
                counts["missing port"] += 1
                item["review"].append("port")
        try:
            ip = ipaddress.ip_address(host)
        except ValueError:
            require(host not in ("NULL", "-") and len(host) <= 253 and
                    all(re.fullmatch(r"[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?", label)
                        for label in host.rstrip(".").split(".")) and not host.endswith(".."))
            counts["names"] += 1
        else:
            require("%" not in host)
            counts["IP literals"] += 1
        item["host"] = host
        items.append(item)
        counts[kind] += 1
    require(items)
    target.mkdir(mode=0o700)
    with (target/"destinations.json").open("x") as out:
        json.dump(dict(format="private-destination-review-v1", draft_sha256=digest,
                       candidates=items), out, indent=2)
    return counts


def main(source, target, scopes=None):
    data = read(source)
    if scopes is not None:
        data = select(data, scopes)
    html = render(*data)
    target.mkdir(mode=0o700)
    (target/"preview.html").write_text(html, encoding="utf-8")
    if scopes:
        (target/"draft.json").write_text(json.dumps(draft(*data), indent=2))
    (target/"review.json").write_text(json.dumps(data[-1], indent=2))


if __name__ == "__main__":
    os.umask(0o077)
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("target", type=Path)
    parser.add_argument("--destinations", metavar="DRAFT_SHA256",
                        help="write private review candidates only, bound to the scoped draft")
    parser.add_argument("--hold", action="append", default=[], metavar="CHECK_ID")
    parser.add_argument("--scope", action="append", metavar="PAGE:ROOT",
                        help="include one page and its top-level monitor group, repeat for more")
    args = parser.parse_args()
    try:
        if args.destinations:
            require(args.scope)
            print(dict(destination_review(args.source, args.target, args.scope, args.hold, args.destinations)))
            sys.exit(0)
        require(not args.hold)
        main(args.source, args.target, args.scope)
    except Exception as exc:
        sys.exit("Review failed: " + type(exc).__name__)
    if args.scope:
        result = json.loads((args.target/"draft.json").read_text())
        checks = sum(r["kind"] != "group" for r in result["entries"])
        print(len(result["pages"]), "pages,", len(result["display_groups"]), "display groups,",
              checks, "paused checks,", len(result["entries"])-checks, "monitor groups")
    print("Private review created. Nothing activated or published.")
