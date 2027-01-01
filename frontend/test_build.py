"""Offline browser checks. Run after npm run build."""
from shutil import which
from email.utils import formatdate
from datetime import datetime, timezone, timedelta
from pathlib import Path
import os
from urllib.parse import urlparse
from playwright.sync_api import sync_playwright

root = Path(__file__).parent / "dist"
def capture(page, name, width):
    dest = os.getenv("TIANSHI_PREVIEW_DIR")
    if dest and width in (360, 1280):
        page.screenshot(path=Path(dest) / f"{name}-{width}.png")

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=which("chromium"))
    for width in (360, 1280, 1920, 3440):
        for app in ("status", "home", "management"):
            p = browser.new_page(viewport={"width":width,"height":850})
            p.set_default_timeout(3000)
            errors = []
            p.on("pageerror", lambda e: errors.append(str(e)))
            calls = []
            endpoint = {"home":"/api/directory", "management":"/api/manage/config",
                        "status":"/status.json"}[app]
            def handle(route):
                url = urlparse(route.request.url)
                calls.append(url.path)
                if app=="home" and url.path=="/api/uptime":
                    return route.fulfill(json=dict(up=2,down=1,unknown=0,degraded=0,uptime24h=99.5,outages=["Storage"]))
                if app=="home" and route.request.url=="https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/svg/proxmox.svg":
                    return route.fulfill(status=200,content_type="image/svg+xml",headers={"Access-Control-Allow-Origin":"*"},body='<svg xmlns="http://www.w3.org/2000/svg" width="32" height="32"/>')
                if url.hostname != "preview.invalid":
                    errors.append("external request")
                    return route.abort()
                if url.path in ("/", "/app.js", "/app.css"):
                    return route.fulfill(path=root / app / (url.path[1:] or "index.html"))
                if app=="management" and url.query=="view=monitors":
                    return route.fulfill(json={"149":[{"State":"up","Checked":datetime.now(timezone.utc).isoformat(),"MS":21}]},headers={"X-Tianshi-Exhausted":"0"})
                if app=="management" and url.query=="view=page-checks&site=one":
                    stamp=datetime.now(timezone.utc)
                    return route.fulfill(json={f"pc-{i}":[dict(
                        State=state if j>11 else "up", MS=18+i*19,
                        Checked=(stamp-timedelta(seconds=(15-j)*30)).isoformat()
                    ) for j in range(16)] for i,state in enumerate(["up","down","up","degraded","up"])},
                        headers={"Date":formatdate(usegmt=True)})
                if app=="management" and url.path==endpoint and route.request.method=="POST":
                    body=route.request.post_data_json
                    if body["Kind"]=="page-check":
                        value=body["Value"]
                        check=dict(ID="pc-example",Name=value["Name"],PageCheck=value["Target"],
                                   Timing=value["Timing"],Paused=value["Paused"])
                        return route.fulfill(json=dict(payload,Revision=payload["Revision"]+1,
                            Config=dict(payload["Config"],Services=[check])))
                if app=="management" and url.path=="/auth/branding":
                    return route.fulfill(json={})
                if url.path != endpoint:
                    errors.append(url.path)
                    return route.abort()
                route.fulfill(status=code, json=payload, headers={"X-CSRF-Token":"fixture","Date":formatdate(usegmt=True)})
            p.route("**/*", handle)
            def visit(body, expected, status=200):
                global payload, code
                payload, code = body, status
                p.goto("https://preview.invalid/")
                p.get_by_text(expected, exact=True).first.wait_for()
                assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
            if app == "status":
                p.add_init_script("const realNow=Date.now; Date.now=()=>realNow()-3600000")
                for seconds, expected in [(0,"Operational"),(180,"Unknown"),(-60,"Unknown")]:
                    stamp = datetime.now(timezone.utc)-timedelta(seconds=seconds)
                    visit({"generated_at":stamp.isoformat(),"services":[{"name":"<b>Test</b>","state":"up"}]},expected)
                    assert "<b>Test</b>" in p.inner_text("article")
                now=datetime.now(timezone.utc)
                visit({"generated_at":(now-timedelta(seconds=1)).isoformat(),"title":"Northstar","theme":{"Background":"#123456","WallpaperID":"flat"},
                       "services":[{"name":"Cloud","group":"Files","state":"up","history":{"days":[-1]*29+[75],"ms":42,"latency":[-1]*29+[42]}}],
                       "events":[{"kind":"incident","title":"Sync delays","message":"Checking <b>storage</b>","scope":"Cloud",
                                  "start":(now-timedelta(hours=1)).isoformat()},
                                 {"kind":"maintenance","title":"Upgrade","message":"Planned","start":(now+timedelta(days=1)).isoformat(),
                                  "end":(now+timedelta(days=2)).isoformat()}]}, "Incident in progress")
                p.get_by_text("Checking <b>storage</b>").wait_for()
                assert p.locator(".timeline summary time").count()==3
                assert p.locator(".timeline details").first.get_attribute("data-phase")=="In progress"
                p.locator(".timeline summary").last.focus()
                p.keyboard.press("Enter")
                assert p.locator(".timeline details").last.evaluate("el=>el.open")
                assert p.locator(".health svg").count()==1
                assert p.locator("article .up svg").count()==1
                assert p.locator(".bars i").count()==30
                assert p.locator(".latency meter").count()==1
                p.get_by_text("Response time", exact=True).click()
                assert p.locator(".plot > span").count()==30
                assert p.locator(".plot meter").is_visible()
                assert p.locator(".plot").evaluate("el=>el.scrollHeight<=el.clientHeight")
                assert p.locator(".plot meter").evaluate("el=>el.value")==42
                assert "Daily check results" not in p.inner_text("main")
                assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
                assert "75% successful today" in p.inner_text("main")
                assert p.locator("header strong").inner_text()=="Northstar"
                assert p.title()=="Northstar · Service status"
                assert "Scheduled" in p.inner_text("main")
                assert p.locator(".statusTools").evaluate("el=>getComputedStyle(el).display")=="flex"
                p.locator(".stateFilters .down").click()
                assert not p.locator("article").count()
                assert "Incident in progress" in p.inner_text(".health")
                p.get_by_text("Clear filters").click()
                p.fill("input","files")
                assert p.locator("article").count()==1
                p.wait_for_function("getComputedStyle(document.body).backgroundColor==='rgb(18, 52, 86)'")
                visit({}, "Status unavailable")
                assert not any(path.startswith("/api") for path in calls)
            elif app == "home":
                link = {"icon":"Server","name":"North","url":"https://north.invalid","description":"Example"}
                visit([{"name":"Hosts","links":[link]}], "Example")
                p.get_by_text("Storage is down").wait_for()
                p.get_by_role("button", name="Dismiss outage").click()
                assert not p.get_by_text("Storage is down").count()
                assert "1 down" in p.inner_text(".availability")
                visit({"Groups":[{"name":"Hosts","links":[link]}],"Widgets":{"Proxmox":True,"Weather":True,"Columns":3,"Clock":True,"SameTab":True},
                       "Weather":{"Place":"Example City","Celsius":14,"Stale":True},
                       "Cluster":{"Nodes":3,"CPU":21,"RAM":43,"RootDisk":51}},"CPU 21%")
                bounds = p.locator(".directory").bounding_box()
                gutter = max(24, min(width * 0.04, 96)) / 2
                assert abs(bounds["x"] - gutter) <= 1
                assert abs(bounds["width"] - (width - 2 * gutter)) <= 1
                assert p.locator(".entries .serviceIcon svg").count()==1
                assert p.locator("meter").count()==3
                assert p.locator(".toolbar .metrics meter").count()==3
                assert p.locator(".entries .cardStats").count()==0
                assert p.locator(".grid section").evaluate("el=>getComputedStyle(el).backgroundColor==='rgba(8, 10, 16, 0.82)'")
                assert p.evaluate("document.body.dataset.wall==='lake' && getComputedStyle(document.body).backgroundImage.includes('url(')")
                assert "99.5%" in p.inner_text(".availability")
                visit({"Groups":[{"name":"Hosts","links":[dict(link,clusterStats=True)]}],
                       "Widgets":{"Proxmox":True,"Clock":True,"SameTab":True,"Weather":True,"Columns":3},
                       "Weather":{"Place":"Example City","Celsius":14,"Stale":True},
                       "Cluster":{"Nodes":3,"CPU":21,"RAM":43,"RootDisk":51}},"CPU 21%")
                assert "RAM 43%" in p.inner_text(".entries .cardStats")
                assert not p.locator(".metrics").count()
                assert "Example City" in p.inner_text("main")
                assert p.locator(".homeMeta time").count()==1
                assert p.locator(".grid").evaluate("el=>getComputedStyle(el).gridTemplateColumns.split(' ').length")==(1 if width==360 else 3)
                assert p.locator(".groupToggle").bounding_box()["width"]>=p.locator(".grid section").bounding_box()["width"]-3
                assert p.locator(".entries a").get_attribute("target")=="_self"
                p.locator(".groupToggle").click()
                assert not p.locator(".entries").count()
                p.fill("input","North")
                assert p.locator(".entries a").count()==1
                p.fill("input","missing")
                p.get_by_text("No matching services").wait_for()
                # Exercise a background refresh without waiting a real minute.
                p.clock.install()
                long_name = "Infrastructure" * 7
                hosts = {"name":long_name, "links":[dict(link, name="N"*120)]}
                apps = {"name":"Apps", "links":[dict(link, name="Calendar", description="Events")]}
                visit([hosts, apps], "Calendar")
                toggle = p.locator(".groupToggle").filter(has_text=long_name)
                toggle.focus()
                p.keyboard.press("Space")
                assert toggle.get_attribute("aria-expanded") == "false"
                payload = [apps, hosts]
                p.clock.fast_forward(61000)
                p.wait_for_function("document.querySelector('.groupToggle').textContent.includes('Apps')")
                assert toggle.get_attribute("aria-expanded") == "false"
                assert p.locator(".entries a").inner_text().startswith("Calendar")
                p.fill("input", "NNNN")
                assert toggle.get_attribute("aria-expanded") == "true"
                p.keyboard.press("Escape")
                assert toggle.get_attribute("aria-expanded") == "false"
                p.evaluate("window.open = (...args) => { window.searchArgs = args }")
                p.fill("input", "  docs & notes  ")
                p.keyboard.press("Enter")
                assert p.evaluate("window.searchArgs") == [
                    "https://www.google.com/search?q=docs%20%26%20notes", "_blank", "noopener,noreferrer"]
                link["icon"]="proxmox.svg"
                visit([{"name":"Hosts","links":[link]}], "Example")
                p.wait_for_function("document.querySelector('.entries img')?.naturalWidth===32")
                directory=[{"name":"Group "+str(i),"links":[dict(link,name=f"Service {i*15+j}",description="X"*90) for j in range(15)]} for i in range(10)]
                visit({"Groups":directory,"Widgets":{"Columns":6,"Compact":True,"Proxmox":True},
                       "Cluster":{"Nodes":3,"CPU":21,"RAM":43,"RootDisk":51}},"Service 149")
                assert p.locator(".entries a").count()==150
                assert p.locator(".toolbar meter").count()==3
                p.locator(".groupToggle").first.focus()
                p.keyboard.press("Space")
                assert p.locator(".entries a").count()==135
                p.fill("input","Service 149")
                assert p.locator(".entries a").count()==1
                link["url"]="javascript:void(0)"
                visit([{"name":"Hosts","links":[link]}],"Directory unavailable")
                visit([], "Directory unavailable",403)
            else:
                visit({"Admin":True,"Revision":1,"Config":{"Sites":[{"ID":"north","Theme":{},"Enabled":True,"Slug":"north","Listings":[{"ServiceID":"1"}]}],"Services":[{"ID":str(i),"Name":f"Service {i}","HomeGroup":"hosts"}
                                   for i in range(150)],"HomeGroups":[{"ID":"hosts","Name":"Hosts"}]}},"1–10 of 150")
                assert p.evaluate("document.body.dataset.light==='no'")
                assert p.locator(".tools button").first.evaluate("""el=>{
                    const style=getComputedStyle(el)
                    return style.backgroundColor==='rgb(255, 255, 255)' && style.backgroundImage==='none'
                }""")
                if width<=760:
                    p.get_by_role("button", name="Open navigation").click()
                    assert p.get_by_role("dialog").is_visible()
                    p.get_by_role("button", name="Hosts", exact=True).click()
                    assert not p.get_by_role("dialog").is_visible()
                else:
                    p.get_by_role("button", name="Collapse sidebar").click()
                    assert p.locator(".sidebar").bounding_box()["width"]==64
                    p.get_by_role("button", name="Expand sidebar").click()
                    assert p.locator(".sidebar").bounding_box()["width"]==264
                    p.get_by_role("button", name="Hosts", exact=True).click()
                assert p.locator("h1").inner_text().startswith("Hosts")
                assert p.locator("h1 .resultCount").inner_text()=="150"
                assert p.locator(".inventory article").nth(1).locator(".visibility").inner_text()=="/status/north/"
                assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
                row=p.locator(".inventory article").first
                assert row.locator(".identity small").bounding_box()["y"] > row.locator(".identity strong").bounding_box()["y"]
                assert row.locator(".visibility").inner_text()=="Private"
                p.select_option('[aria-label="Filter services"]',"public")
                p.get_by_text("1–1 of 1").wait_for()
                p.locator(".inventory article").first.wait_for()
                assert p.locator(".inventory article").count()==1
                assert p.locator(".inventory").bounding_box()["height"]<190
                assert not p.locator(".pagination").count()
                p.select_option('[aria-label="Filter services"]',"all")
                p.select_option('[aria-label="Rows per page"]',"25")
                p.get_by_text("1–25 of 150").wait_for()
                p.select_option('[aria-label="Rows per page"]',"10")
                p.get_by_text("Next", exact=True).click()
                p.get_by_text("11–20 of 150").wait_for()
                p.fill("input","Service 149")
                p.get_by_text("1–1 of 1").wait_for()
                p.get_by_role("button",name="Monitor Service 149",exact=True).click()
                p.locator(".monitors h2").filter(has_text="Service 149").wait_for()
                timing=p.locator(".checkTiming")
                assert timing.locator("button").is_disabled()
                timing.get_by_label("Check interval").select_option("60")
                timing.get_by_label("Mark down after").select_option("3")
                with p.expect_request(lambda r:r.method=="POST") as pending:
                    timing.get_by_role("button",name="Save timing").click()
                posted=pending.value.post_data_json
                assert posted["Kind"]=="timing" and posted["ID"]=="149"
                assert posted["Value"]=={"IntervalSeconds":60,"FailureThreshold":3}
                p.get_by_text("Saved",exact=True).first.wait_for()
                assert timing.evaluate("e=>e.scrollWidth<=e.clientWidth")
                assert p.locator(".monitorFilters button").count()==6
                p.locator(".miniTrend .up").wait_for(state="attached")
                p.locator(".monitorFilters .up").click()
                assert p.locator(".monitorName").count()==1
                visit({"Admin":True,"GroupsEnabled":True,"Revision":1,"Config":{}}, "No entries yet.")
                assert p.locator(".inventory").bounding_box()["height"]<120
                if width<=760:
                    p.get_by_role("button", name="Open navigation").click()
                p.get_by_role("button",name="Permissions",exact=True).click()
                p.get_by_role("button",name="Assign access",exact=True).click()
                assert p.locator('[name="Principal"]').input_value()=="group"
                p.select_option('[name="Principal"]',"user")
                assert p.locator('[name="Principal"]').input_value()=="user"
                p.get_by_role("button",name="Cancel",exact=True).click()
                if width<=760:
                    p.get_by_role("button", name="Open navigation").click()
                p.get_by_role("button", name="Appearance",exact=True).click()
                for target in ("Sign-in screen","Default status page"):
                    p.locator("article").filter(has_text=target).get_by_text("Edit",exact=True).click()
                    p.locator(".artPicker").first.wait_for()
                    assert p.locator("fieldset").first.evaluate("el=>el.scrollWidth<=el.clientWidth")
                    if target=="Default status page":
                        p.fill('[name="Notice"]',"Keep this notice")
                        p.get_by_role("button",name="Reset appearance").click()
                        assert p.input_value('[name="Notice"]')=="Keep this notice"
                    p.get_by_role("button",name="Cancel",exact=True).click()
                scoped = {"Admin":False,"Revision":1,"Config":{"Sites":[{"ID":"one","Slug":"studio","Enabled":True,"Theme":{"Title":"Studio"}}]}}
                parent=dict(Limit=4,Kind="tcp",Network="192.0.2.0/24",Port=443,Zone="demo",Host="",Path="")
                shared=[dict(Name=name,ID=str(i)) for i,name in enumerate(
                    ["Web portal","Customer API","File storage","Mail delivery","Login","Database"])]
                visit(dict(scoped,Admin=True,PageRules=[parent],Config=dict(scoped["Config"],Services=shared)),"Web portal")
                if width<=760:
                    p.get_by_role("button", name="Open navigation").click()
                p.get_by_role("button",name="Status pages",exact=True).click()
                p.get_by_role("button",name="Services & address").click()
                p.get_by_label("Find shared services").fill("portal")
                assert p.locator(".siteShared .assignment").count()==1
                p.get_by_label("Web portal",exact=True).check()
                p.get_by_label("Public name").fill("Website")
                p.get_by_label("Find shared services").fill("storage")
                assert p.locator(".siteShared .assignment").count()==2
                p.get_by_label("Find shared services").clear()
                p.get_by_label("Monitoring network").select_option("demo")
                p.get_by_label("Add allowed destination").select_option("0")
                p.get_by_label("IP address or subnet").fill("192.0.2.7")
                p.get_by_label("Checks reserved for this page").fill("2")
                assert p.locator(".networkAllocation").evaluate("e=>e.scrollWidth<=e.clientWidth")
                capture(p,"network",width)
                p.once("dialog",lambda dialog:dialog.accept())
                with p.expect_request(lambda r:r.method=="POST") as pending:
                    p.get_by_role("button",name="Save changes").click()
                network=pending.value.post_data_json["Value"]["Network"]
                assert pending.value.post_data_json["Value"]["Listings"]==[dict(ServiceID="0",Label="Website",Group="Services",History=False)]
                assert network==[dict(parent,Limit=2,Network="192.0.2.7/32")]
                p.get_by_text("Saved",exact=True).first.wait_for()
                imported=dict(ID="kuma-check-17",Name="Private sample",HomeGroup="kuma-group-9",
                              Paused=True,Timing=dict(IntervalSeconds=60,FailureThreshold=3))
                destination=dict(ID="kuma-page-8",Slug="demo",Theme={"Title":"Test page"},
                                 Zone="demo",Network=network,Enabled=False)
                visit(dict(Admin=True,Revision=8,KumaImports=[imported["ID"]],PageRules=[parent],
                           Config=dict(Services=[imported,dict(ID="ordinary",Name="Local portal",HomeGroup="local")],Sites=[destination],
                                       HomeGroups=[dict(ID="kuma-group-9",Name="Private hosts",Hidden=True),
                                                   dict(ID="local",Name="Local links",Hidden=True)])),
                      "Local portal")
                assert not p.get_by_text("Private sample",exact=True).count()
                if width<=760:
                    p.get_by_role("button", name="Open navigation").click()
                p.get_by_role("button",name="Home groups",exact=True).click()
                p.locator("article").filter(has_text="Local links").wait_for()
                assert "Private hosts" not in p.locator("body").inner_text()
                if width<=760:
                    p.get_by_role("button", name="Open navigation").click()
                p.get_by_role("button",name="Monitors",exact=True).click()
                p.get_by_text("Paused Kuma imports (1)",exact=True).click()
                assert "Private hosts" in p.locator(".pendingChecks").inner_text()
                assert "Private sample" in p.locator(".pendingChecks").inner_text()
                p.get_by_role("button",name="Open status pages").click()
                p.get_by_role("button",name="Page monitors",exact=True).click()
                p.get_by_label("Paused Kuma imports").select_option(imported["ID"])
                p.get_by_role("button",name="Review import",exact=True).click()
                assert p.get_by_label("Pause checks").is_disabled()
                assert p.get_by_label("Show on this status page").is_disabled()
                assert p.get_by_label("Consecutive failures").input_value()=="3"
                p.get_by_label("Check and network").select_option("0")
                assert not p.locator(".pageChecks form").evaluate("el=>el.checkValidity()")
                p.get_by_label("I verified this older import").check()
                capture(p,"migration",width)
                p.once("dialog",lambda d:d.accept())
                with p.expect_request(lambda r:r.method=="POST") as pending:
                    p.get_by_role("button",name="Move paused check").click()
                posted=pending.value.post_data_json
                assert posted["Kind"]=="adopt-kuma" and posted["ID"]==destination["ID"]
                assert posted["Value"]["ID"]==imported["ID"] and not posted["Value"]["Target"]["Listed"]
                p.get_by_text("Saved",exact=True).first.wait_for()
                names=["Customer portal","Background jobs","File storage","Search index","Office gateway"]
                checks=[dict(ID=f"pc-{i}",Name=name,Paused=i==4,PageCheck=dict(
                    Site="one",Zone="demo",Kind="tcp",IP=f"192.0.2.{i+1}",Port=443,Host="",Path="",
                    Seconds=5,Listed=i in (0,2),Label=name,Group="Apps",History=False))
                    for i,name in enumerate(names)]
                sample=dict(ID="one",Slug="studio",Enabled=True,Theme={"Title":"Studio"},Zone="demo")
                other=[dict(sample,ID=i,Slug=i,Theme={"Title":i.title()}) for i in ("two","three","four")]
                visit(dict(Admin=False,Revision=2,Roles={"one":"editor","two":"editor","three":"viewer","four":"responder"},PageRules=[dict(parent,Limit=10)],
                           Config=dict(Services=checks,Sites=[sample,*other])),"Studio")
                p.get_by_text("Page monitors",exact=True).first.click()
                switch=p.locator(".pageCheckHeading select")
                assert set(switch.locator("option").evaluate_all("os=>os.map(o=>o.value)"))=={"one","two"}
                switch.select_option("one")
                p.get_by_label("Search page monitors").fill("gateway")
                switch.select_option("two")
                assert not p.locator(".checkLine").count()
                switch.select_option("one")
                assert p.get_by_label("Search page monitors").input_value()==""
                p.locator(".checkLine .healthText.down").wait_for()
                assert p.locator(".checkLine").count()==5
                assert p.locator(".checkLine .miniTrend").count()==4
                assert p.locator(".pageChecks>section").evaluate("e=>e.scrollWidth<=e.clientWidth")
                capture(p,"list",width)
                p.get_by_label("Filter by health").select_option("down")
                assert p.locator(".checkLine").count()==1
                assert "Background jobs" in p.locator(".checkLine").inner_text()
                p.get_by_label("Search page monitors").fill("gateway")
                p.get_by_role("button",name="Clear filters").click()
                p.get_by_label("Search page monitors").fill("192.0.2.3")
                assert p.locator(".checkLine").count()==1
                p.get_by_role("button",name="Edit",exact=True).click()
                assert p.get_by_label("Check interval").input_value()=="0"
                assert p.get_by_label("Consecutive failures").input_value()=="0"
                assert p.get_by_role("button",name="Delete",exact=True).is_visible()
                assert switch.is_disabled()
                for role in ("viewer","editor","responder"):
                    visit(dict(scoped,Roles={"one":role}), "Studio")
                    assert not p.locator("nav button[aria-label=Permissions],nav button[aria-label=Monitors]").count()
                    assert p.get_by_text("Appearance & notice",exact=True).count()==int(role=="editor")
                    assert p.get_by_text("Page monitors",exact=True).count()==int(role=="editor")
                    if role=="editor":
                        scoped["Config"]["Sites"][0]["Zone"]="demo"
                        scoped["Config"]["Sites"][0]["Network"]=network
                        visit(dict(scoped,Roles={"one":role}),"Studio")
                        p.get_by_text("Page monitors",exact=True).click()
                        p.get_by_role("button",name="Add monitor").click()
                        assert p.get_by_label("Pinned IP address").input_value()=="192.0.2.7"
                        assert p.get_by_label("Pinned IP address").get_attribute("readonly") is not None
                        del scoped["Config"]["Sites"][0]["Network"]
                        rule=dict(Limit=2,Kind="tcp",Network="192.0.2.0/24",Port=443,Zone="demo",Host="",Path="")
                        visit(dict(scoped,Roles={"one":role},PageRules=[rule]),"Studio")
                        p.get_by_text("Page monitors",exact=True).click()
                        p.get_by_role("button",name="Add monitor").click()
                        p.get_by_label("Monitor name").fill("Private check")
                        p.get_by_label("Pinned IP address").fill("192.0.2.7")
                        assert p.locator(".pageChecks").evaluate("e=>e.scrollWidth<=e.clientWidth")
                        capture(p,"monitor",width)
                        with p.expect_request(lambda r:r.method=="POST") as pending:
                            p.get_by_role("button",name="Save monitor").click()
                        body=pending.value.post_data_json
                        assert body["Kind"]=="page-check" and body["ID"]=="one"
                        assert body["Value"]["Paused"] and not body["Value"]["Target"]["Listed"]
                        assert body["Value"]["Target"]["IP"]=="192.0.2.7"
                        p.get_by_text("Saved",exact=True).first.wait_for()
                        p.get_by_text("Private check",exact=True).wait_for()
                        p.get_by_role("button",name="Duplicate",exact=True).click()
                        assert p.get_by_label("Monitor name").input_value()=="Private check copy"
                        assert p.get_by_label("Pause checks").is_checked()
                        assert not p.get_by_label("Show on this status page").is_checked()
                        p.get_by_role("button",name="Cancel",exact=True).click()
                        p.get_by_role("button",name="Edit",exact=True).click()
                        assert p.get_by_label("Pinned IP address").input_value()=="192.0.2.7"
                    assert bool(p.locator('nav button[aria-label="Incidents & maintenance"]').count())==(role=="responder")
                    if role=="responder":
                        if width<=760:
                            p.get_by_role("button", name="Open navigation").click()
                        p.get_by_role("button", name="Incidents & maintenance",exact=True).click()
                        p.get_by_role("button", name="Add event",exact=True).click()
                        assert p.locator("select").first.input_value()=="one"
                        assert not p.locator('[name="ServiceID"]').count()
                visit({}, "Sign in with Pocket ID",401)
                assert not p.locator("article").count()
                assert p.locator(".entryScreen").count()==1
                assert p.locator(".entryBar").evaluate("el => el.clientWidth === document.documentElement.clientWidth")
                assert p.locator(".entryMessage").evaluate("el => el.clientWidth > 150")
                assert p.get_by_role("link",name="Sign in with Pocket ID").get_attribute("href")=="/auth/login"
                assert p.evaluate("document.body.dataset.wall==='lake'")
                visit({},"Waiting for access",403)
                assert p.get_by_role("button",name="Sign out").count()==1
                assert p.locator(".entryScreen").count()==1
                assert p.locator(".entryBar").evaluate("el => el.clientWidth === document.documentElement.clientWidth")
                assert p.locator(".entryMessage").evaluate("el => el.clientWidth > 150")
            assert not errors, errors
            print(width, app, "passed", flush=True)
            p.close()
    browser.close()
