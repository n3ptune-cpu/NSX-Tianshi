"""Offline Homepage review. No database access, requests or widget credentials."""
import base64
import json
import os
from pathlib import Path
import re
import sys
from urllib.parse import urlsplit


def prepare(groups):
    draft = {"HomeGroups": [], "Services": []}
    view = []
    review = []
    for i, group in enumerate(groups, 1):
        (title, items), = group.items()
        gid = f"homepage-{i}"
        draft["HomeGroups"].append(dict(ID=gid, Name=title, Hidden=True))
        links = []
        view.append(dict(name=title, links=links))
        for j, entry in enumerate(items, 1):
            (name, data), = entry.items()
            sid = f"{gid}-{j}"
            icon = data.get("icon", "")
            if icon != "" and not re.fullmatch(r"[a-z0-9][a-z0-9_-]{0,90}(?:\.(?:png|svg|webp))?(?:-#[A-Fa-f0-9]{6})?", icon):
                icon = ""
                review.append((sid, "icon"))
            description = data.get("description", "")
            if not all(isinstance(v, str) for v in [title, name, description]):
                raise ValueError()
            links.append(dict(name=name, icon=icon, description=description, url="https://preview.invalid/"))
            href = data.get("href", "")
            if (data.get("widget") or {}).get("type") == "uptimekuma":
                review.append((sid, "retired monitor"))
                continue
            try:
                u = urlsplit(href)
                if (u.scheme not in ("http", "https") or not u.hostname or u.username is not None
                        or u.query or u.fragment or "\\" in href or u.port == 0
                        or re.search(r"[\x00-\x20\x7f]", href) or "{{" in href):
                    raise ValueError()
            except ValueError:
                review.append((sid, "link"))
                continue
            draft["Services"].append(dict(ID=sid, HomeGroup=gid, Name=name, Description=description,
                                          URL=href, Icon=icon, Paused=True, ShowHome=False,
                                          Published=False, HomeStats=False, HomeUptime=False))
    return draft, view, review


def preview(view, assets):
    data = dict(Groups=view, Theme=dict(WallpaperID="lake", Dimming=55),
                Widgets=dict(Clock=True, Columns=3, Proxmox=True))
    payload = json.dumps(data, ensure_ascii=True).replace("<", r"\u003c")
    script = base64.b64encode((assets / "app.js").read_bytes()).decode()
    style = (assets / "app.css").read_text()
    return """<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="referrer" content="no-referrer">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'unsafe-inline' data:; style-src 'unsafe-inline'; img-src data: https://cdn.jsdelivr.net; base-uri 'none'; form-action 'none'">
<title>Tianshi Home review</title><style>""" + style + """
.directory a{cursor:default}#review{font:13px system-ui;text-align:center;padding:8px;color:white;background:#151525}
</style><div id="review">Private preview · Links disabled · No live statistics</div>
<div id="root"></div><script>
const directory=""" + payload + """;
window.fetch=async path=>new Response(JSON.stringify(path==='/api/directory'?directory:{up:0,down:0,unknown:0,degraded:0,outages:[],uptime24h:null}));
window.open=()=>null;
for(const event of ['click','auxclick'])document.addEventListener(event,e=>{if(e.target.closest('a'))e.preventDefault()},true);
</script><script src="data:text/javascript;base64,""" + script + """"></script>"""


if __name__ == "__main__":
    import yaml
    os.umask(0o077)
    try:
        source, assets, target = map(Path, sys.argv[1:])
        if source.stat().st_size > 1024 * 1024:
            raise ValueError()
        draft, view, review = prepare(yaml.safe_load(source.read_text()))
        html = preview(view, assets)
        target.mkdir(mode=0o700)
        (target / "draft.json").write_text(json.dumps(draft))
        (target / "review.json").write_text(json.dumps(review))
        (target / "preview.html").write_text(html)
        print(len(view), "groups,", len(draft["Services"]), "draft links, review", review)
    except Exception as exc:
        sys.exit("Review failed: " + type(exc).__name__)
