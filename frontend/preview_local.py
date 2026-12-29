"""Loopback-only visual review of built assets with fictional data, no backend."""
import json
import os
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from threading import Thread

DIST = Path(__file__).resolve().parent / "dist"
HOME, STATUS = 8765, 8766
GROUPS = ["Infrastructure", "Services", "Quick links"]
ITEMS = [
    ("North", "Virtualisation host"), ("AdGuard Home", "DNS filtering"), ("Orchard", "Storage"),
    ("Atlas", "Service status"), ("Iris", "Identity provider"), ("Quartz", "Private cloud"),
    ("Documentation", "Operator handbook"), ("Calendar", "Maintenance windows"), ("Projects", "Repositories"),
]
ICONS = ["Server", "Network", "Storage", "Activity", "Shield", "Cloud", "Book", "Calendar", "Code"]
TITLE = os.getenv("TIANSHI_PREVIEW_TITLE", "Northstar")[:80]
CONFIG = {
    "HomeGroups": [{"ID": str(i), "Name": name} for i, name in enumerate(GROUPS)],
    "StatusGroups": [{"ID": "public", "Name": "Platform"}],
    "Services": [
        {"ID": str(i), "Icon": ICONS[i], "Name": name, "Description": desc, "HomeGroup": str(i // 3),
         "ClusterStats": False, "HomeStats": i == 1, "HomeUptime": True, "ShowHome": True, "URL": "https://" + name.lower().replace(" ", "-") + ".invalid",
         "Published": 3 <= i < 6, "PublicLabel": name if 3 <= i < 6 else "",
         "StatusGroup": "public" if 3 <= i < 6 else ""}
        for i, (name, desc) in enumerate(ITEMS)
    ],
    "Home": {"WallpaperID": "lake", "Dimming": 55}, "Management": {}, "Status": {"Title": TITLE},
    "Widgets": {"Weather": True, "City": "Example", "Proxmox": True}, "Events": [],
}


CONFIG["Sites"] = [{"ID":"studio","Slug":"studio","Theme":{"Title":"Studio"},"Notice":"Studio updates","Enabled":True,
                    "Listings":[{"ServiceID":"3","Group":"Platform","Label":"Atlas","History":True}]}]
CONFIG["Grants"] = [{"ID":"one","SiteID":"studio","Subject":"example-editor","Role":"editor"}]


def readings():
    from datetime import timedelta
    now = datetime.now(timezone.utc)
    return {str(i): [{"Checked":(now-timedelta(seconds=30*j)).isoformat(), "State":"degraded" if i==4 and j<3 else "up","MS":30+i+j}
                      for j in reversed(range(30))] for i in range(6)}


def directory():
    return {
        "Groups": [{"name": name, "links": [
            {"clusterStats": s["ClusterStats"], "icon": s["Icon"], "name": s["Name"], "description": s["Description"], "url": s["URL"],
             "stats": ["Queries 12,480", "Blocked 936", "7.5% blocked"] if s["HomeStats"] else []}
            for s in CONFIG["Services"] if s["HomeGroup"] == str(i)
        ]} for i, name in enumerate(GROUPS)],
        "Theme": CONFIG["Home"], "Widgets": CONFIG["Widgets"],
        "Weather": {"Place": "Example", "Celsius": 16, "Stale": False, "Code": 1},
        "Cluster": {"Nodes": 3, "CPU": 23, "RAM": 61, "RootDisk": 47},
    }


def status():
    return {"title": TITLE, "generated_at": datetime.now(timezone.utc).isoformat(), "events": [],
            "services": [
                {"name": name, "group": "Platform", "state": state,
                 "history": {"days": [-1, 100, 92] + [100] * 26 + [today],
                             "latency": [-1] + [ms + (j % 5) * 4 for j in range(28)] + [ms], "ms": ms}}
                for name, state, today, ms in [
                    ("Atlas", "up", 100, 32), ("Iris", "degraded", 94, 186), ("Quartz", "up", 100, 51)
                ]]}


def assets(app, prefix="/"):
    routes = {}
    for filename, mime in [("index.html", "text/html"), ("app.js", "text/javascript"), ("app.css", "text/css")]:
        body = (DIST / app / filename).read_bytes()
        if filename == "index.html":
            body = body.replace(b'<div id="root">', b'<aside id="demo">Sample data &middot; Read only</aside><div id="root">')
        if filename == "app.css":
            body += b'\n#demo{position:fixed;bottom:0;right:0;z-index:99;padding:4px 10px;background:#101010;color:white;font:12px system-ui;pointer-events:none}'
        routes[prefix + ("" if filename == "index.html" else filename)] = (mime, body)
    return routes


class Preview(BaseHTTPRequestHandler):
    def do_GET(self):
        port = self.server.server_port
        if self.headers.get("Host") != f"127.0.0.1:{port}":
            return self.send_error(403)
        if port == HOME and self.path in ("/manage/?sign-in-preview", "/manage/?waiting-preview"):
            mode = "signin" if self.path.endswith("sign-in-preview") else "waiting"
            self.send_response(303)
            self.send_header("Location", "/manage/")
            self.send_header("Set-Cookie", f"tianshi-preview={mode}; Path=/; Max-Age=300; HttpOnly; SameSite=Strict")
            self.end_headers()
            return
        if port == HOME and self.path == "/api/manage/config":
            mode = next((part.strip() for part in self.headers.get("Cookie", "").split(";") if part.strip().startswith("tianshi-preview=")), "")
            if mode == "tianshi-preview=signin":
                return self.send_error(401)
            if mode == "tianshi-preview=waiting":
                return self.send_error(403)
        if port == HOME and self.path == "/home":
            self.send_response(303)
            self.send_header("Location", "/")
            self.end_headers()
            return
        if self.path in self.server.assets:
            mime, body = self.server.assets[self.path]
        elif self.path in self.server.fixtures:
            mime = "application/json"
            body = json.dumps(self.server.fixtures[self.path]()).encode()
        else:
            return self.send_error(404)
        self.send_response(200)
        self.send_header("Content-Type", mime + "; charset=utf-8")
        self.send_header("Referrer-Policy", "no-referrer")
        self.send_header("Cache-Control", "no-store")
        icons = " https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/ https://cdn.jsdelivr.net/gh/selfhst/icons@main/ https://cdn.jsdelivr.net/npm/@mdi/svg@latest/svg/ https://cdn.jsdelivr.net/npm/simple-icons@latest/icons/" if port == HOME else ""
        self.send_header("Content-Security-Policy", f"default-src 'self'; img-src 'self' data:{icons}; frame-ancestors 'none'; form-action 'none'")
        if self.path == "/api/manage/config":
            self.send_header("X-CSRF-Token", "fixture")
        self.end_headers()
        self.wfile.write(body)

    def do_POST(self):
        self.send_error(405)


def main():
    with ThreadingHTTPServer(("127.0.0.1", HOME), Preview) as home, ThreadingHTTPServer(("127.0.0.1", STATUS), Preview) as report:
        home.assets = assets("home") | assets("management", "/manage/")
        home.fixtures = {"/api/directory": directory, "/api/manage/config": lambda: {"Admin": True, "Revision": 1, "Config": CONFIG}}
        home.fixtures["/api/manage/config?view=monitors"] = readings
        home.fixtures["/auth/branding"] = lambda: {}
        home.fixtures["/api/uptime"] = lambda: dict(up=8, down=1, degraded=0, unknown=0, uptime24h=99.7, outages=["Orchard"])
        report.assets = assets("status") | assets("status", "/status/studio/")
        report.fixtures = {"/status.json": status, "/status/studio/status.json": lambda: {
            **status(), "title":"Studio", "notice":"Studio updates", "services":status()["services"][:1]}}
        Thread(target=report.serve_forever, daemon=True).start()
        print("Read-only preview on 127.0.0.1 ports 8765 and 8766. Use /manage/?sign-in-preview or /manage/?waiting-preview to review entry states. Ctrl+C to stop.", flush=True)
        try:
            home.serve_forever()
        except KeyboardInterrupt:
            pass
        finally:
            report.shutdown()


if __name__ == "__main__":
    main()
