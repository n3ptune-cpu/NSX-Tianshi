"""Loopback-only mixed grants and live revocation with the Go fake issuer."""
from shutil import which
import sys
from urllib.parse import urlparse
from playwright.sync_api import sync_playwright

origin = sys.argv[1]
assert urlparse(origin).hostname == "127.0.0.1"
config = origin + "/api/manage/config"


def login(session, subject, expected=303):
    # The test issuer echoes the synthetic subject as its authorization code.
    flow = session.request.get(origin + "/auth/login", max_redirects=0)
    assert flow.status == 303
    path = flow.headers["location"]
    assert path.startswith("/auth/callback?state=") and path.endswith("&code=owner")
    result = session.request.get(origin + path.removesuffix("owner") + subject, max_redirects=0)
    assert result.status == expected, result.status


def change(session, kind, key, value, expected=200):
    current = session.request.get(config)
    assert current.status == 200
    headers = {"Origin": origin, "X-CSRF-Token": current.headers["x-csrf-token"]}
    data = dict(Kind=kind, ID=key, Value=value, Approved=True, Revision=current.json()["Revision"])
    result = session.request.post(config, data=data, headers=headers)
    assert result.status == expected, (kind, key, result.status)


with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=which("chromium"))
    owner = browser.new_context(ignore_https_errors=True)
    guest = browser.new_context(ignore_https_errors=True)
    guest.set_default_timeout(5000)
    login(owner, "owner")
    login(guest, "guest", 403)
    import base64
    demo = owner.new_page()
    demo.goto(origin + "/manage/")
    demo.get_by_role("button", name="Appearance", exact=True).click()
    demo.locator("article").filter(has_text="Sign-in screen").get_by_text("Edit").click()
    png = demo.evaluate("""() => {const c=document.createElement('canvas');c.width=c.height=32;
        c.getContext('2d').fillRect(0,0,20,20);return c.toDataURL().split(',')[1]}""")
    for field in ("Logo","Favicon"):
        demo.get_by_label(field, exact=True).set_input_files(dict(name="mark.png",mimeType="image/png",buffer=base64.b64decode(png)))
        demo.get_by_alt_text(field+" preview").wait_for()
    demo.select_option('[name="Position"]',"right")
    demo.once("dialog",lambda d:d.accept())
    demo.get_by_role("button",name="Save changes").click()
    demo.get_by_text("Saved",exact=True).wait_for()
    brand = guest.request.get(origin+"/auth/branding").json()
    assert brand["Position"]=="right" and brand["Logo"]==brand["Favicon"] and brand["Logo"].startswith("png:")
    assert "Services" not in brand and "Management" not in brand
    visitor=guest.new_page()
    visitor.goto(origin+"/manage/")
    visitor.locator('body[data-logo="custom"]').wait_for()
    visitor.locator('link[rel=icon][href^="data:image/png"]').wait_for(state="attached")
    assert visitor.evaluate("document.body.style.backgroundPosition.includes('right') || document.body.style.backgroundPosition.includes('100%')")
    visitor.close()
    demo.reload()
    demo.get_by_role("button", name="Appearance", exact=True).click()
    demo.locator("article").filter(has_text="Sign-in screen").get_by_text("Edit").click()
    demo.get_by_alt_text("Logo preview").wait_for()
    demo.get_by_role("button",name="Remove logo").click()
    assert not demo.get_by_alt_text("Logo preview").count()
    demo.get_by_role("button",name="Reset appearance").click()
    assert not demo.get_by_alt_text("Favicon preview").count()
    demo.close()
    for site in ("north", "south", "west"):
        change(owner, "site", site, dict(ID=site, Slug=site, Theme=dict(Title=site.title())))
    change(owner,"presentation","west",dict(Theme=dict(Title="West",Logo=brand["Logo"])))
    change(owner,"theme","Management",dict(Favicon=brand["Logo"]))
    assert guest.request.get(origin+"/auth/branding").json()==brand
    for site, role in (("north", "editor"), ("south", "viewer")):
        change(owner, "grant", site, dict(ID=site, SiteID=site, Subject="guest", Role=role))

    login(guest, "guest")
    change(guest,"theme","SignIn",dict(Logo=brand["Logo"]),403)
    assert brand["Logo"] not in guest.request.get(config).text()
    assert "Access" not in guest.request.get(config).json()
    page = guest.new_page()
    page.goto(origin + "/manage/")
    page.get_by_text("South", exact=True).wait_for()
    assert page.locator(".inventory article").count() == 2
    assert page.get_by_text("Appearance & notice", exact=True).count() == 1
    assert guest.request.get(origin + "/api/manage/services").status == 403
    assert guest.request.get(config + "?view=monitors").status == 403
    assert guest.request.get(origin + "/api/directory").status == 200
    for site in ("south", "west", "default"):
        change(guest, "presentation", site, dict(Theme=dict(Title="Denied")), 403)

    page.get_by_text("Appearance & notice", exact=True).click()
    page.get_by_label("Logo",exact=True).set_input_files(dict(name="mark.png",mimeType="image/png",buffer=base64.b64decode(png)))
    page.get_by_alt_text("Logo preview").wait_for()
    page.fill('[name="Notice"]', "North update")
    page.once("dialog", lambda d: d.accept())
    page.get_by_role("button", name="Save changes", exact=True).click()
    page.get_by_text("Saved", exact=True).wait_for()
    sites = owner.request.get(config).json()["Config"]["Sites"]
    assert {s["ID"] for s in sites if s["Theme"].get("Logo")}=={"north","west"}
    assert {s["ID"]: s["Notice"] for s in sites} == {"north":"North update", "south":"", "west":""}

    change(owner, "revoke", "north", {})
    change(guest, "presentation", "north", dict(Theme=dict(Title="Denied")), 403)
    page.reload()
    page.get_by_text("South", exact=True).wait_for()
    assert page.locator(".inventory article").count() == 1
    assert not page.get_by_text("Appearance & notice", exact=True).count()
    change(owner, "grant", "west", dict(ID="west", SiteID="west", Subject="guest", Role="responder"))
    page.reload()
    page.get_by_role("button", name="Incidents & maintenance", exact=True).click()
    page.get_by_role("button", name="Add event", exact=True).click()
    assert page.locator("select").first.input_value() == "west"
    assert not page.locator('[name="ServiceID"]').count()
    page.fill('[name="Title"]', "West update")
    page.fill('[name="Message"]', "Checking availability")
    page.fill('[name="Start"]', "2026-12-28T12:00")
    page.once("dialog", lambda d: d.accept())
    page.get_by_role("button", name="Save changes", exact=True).click()
    page.get_by_text("Saved", exact=True).wait_for()
    event, = owner.request.get(config).json()["Config"]["Events"]
    assert event["SiteID"] == "west" and event["NoticeOnly"]
    change(guest, "event", event["ID"], dict(event, SiteID="south"), 403)
    change(guest, "event", event["ID"], dict(event, ServiceID="unassigned"), 403)
    change(guest, "delete-event", event["ID"], {}, 403)
    change(owner, "delete-event", event["ID"], {})
    assert not owner.request.get(config).json()["Config"]["Events"]
    change(owner, "revoke", "west", {})
    page.get_by_role("button", name="Sign out", exact=True).click()
    page.wait_for_url(origin + "/")
    assert guest.request.get(config).status == 401
    login(guest, "guest")
    change(owner, "revoke", "south", {})
    assert guest.request.get(config).status == 401
    login(guest, "guest", 403)
    change(owner, "grant", "south", dict(ID="south", SiteID="south", Subject="guest", Role="viewer"))
    assert guest.request.get(config).status == 401
    login(guest, "guest")
    assert guest.request.get(config).status == 200
    # Both sessions stay idle throughout revoke and identical regrant.
    idle = browser.new_context(ignore_https_errors=True)
    login(idle, "guest")
    token = idle.request.get(config).headers["x-csrf-token"]
    change(owner, "revoke", "south", {})
    change(owner, "grant", "south", dict(ID="south", SiteID="south", Subject="guest", Role="viewer", Generation=0))
    assert guest.request.get(config).status == 401
    assert idle.request.post(config, data={}, headers={"Origin": origin, "X-CSRF-Token": token}).status == 401
    login(guest, "guest")
    assert guest.request.get(config).status == 200
    browser.close()
