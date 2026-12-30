"""Invoked only by the disposable loopback browser test."""
from shutil import which
import sys
from urllib.parse import urlparse
from playwright.sync_api import expect, sync_playwright
origin = sys.argv[1]
assert urlparse(origin).hostname == "127.0.0.1"
with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=which("chromium"))
    session = browser.new_context(ignore_https_errors=True)
    session.set_default_timeout(3500)
    p = session.new_page()
    p.goto(origin+"/manage/")
    p.get_by_role("link",name="Sign in with Pocket ID",exact=True).click()
    p.get_by_role("button",name="Home groups",exact=True).wait_for()
    def button(name):
        p.get_by_role("button", name=name, exact=True).click()
    def save():
        button("Save changes")
        p.get_by_text("Saved",exact=True).wait_for()
    button("Home groups")
    button("Add home group")
    p.fill('[name="Name"]',"Storage")
    session.clear_cookies()
    button("Save changes")
    with p.expect_popup() as popup:
        p.get_by_role("link", name="Sign in with Pocket ID").click()
    popup.value.get_by_role("button", name="Home groups", exact=True).wait_for()
    popup.value.close()
    button("Resume editing")
    p.get_by_text("Session restored.", exact=False).wait_for()
    assert p.input_value('[name="Name"]') == "Storage"
    save()
    button("Add home group")
    p.fill('[name="Name"]',"Temporary")
    save()
    temp=p.locator("article").filter(has_text="Temporary")
    temp.get_by_text("Move up").click()
    p.locator("article").first.get_by_text("Temporary",exact=True).wait_for()
    p.once("dialog",lambda d:d.accept())
    temp.get_by_text("Delete empty group").click()
    temp.wait_for(state="detached")
    button("All services")
    button("Add service")
    p.fill('[name="Name"]',"Original")
    p.fill('[name="URL"]',"https://example.invalid")
    button("Server")
    p.check('[name="ClusterStats"]')
    p.check('[name="ShowHome"]')
    save()
    p.reload()
    p.get_by_text("Original",exact=True).wait_for()
    second=session.new_page()
    second.goto(origin+"/manage/")
    second.get_by_text("Edit",exact=True).click()
    button("Edit")
    p.fill('[name="Name"]',"Edited")
    save()
    second.fill('[name="Name"]',"Conflicting")
    second.get_by_text("Save changes",exact=True).click()
    second.get_by_text("Another editor saved",exact=False).wait_for()
    assert second.input_value('[name="Name"]')=="Conflicting"
    button("Appearance")
    p.locator("article").filter(has_text="Management").get_by_text("Edit").click()
    p.select_option('[name="WallpaperID"]',"flat")
    p.fill('[name="Background"]',"#345678")
    save()
    p.reload()
    expect(p.locator("body")).to_have_css("background-color", "rgb(52, 86, 120)", timeout=3500)
    button("Appearance")
    p.locator("article").filter(has_text="Home").get_by_text("Edit").click()
    p.select_option('[name="WallpaperID"]',"flat")
    p.fill('[name="Background"]',"#112233")
    p.fill('[name="PanelTransparency"]',"35")
    p.fill('[name="ButtonTransparency"]',"100")
    p.fill('[name="ButtonInk"]',"#fafafa")
    save()
    button("Widgets")
    button("Edit")
    p.check('[name="Compact"]')
    p.check('[name="Clock"]')
    p.check('[name="SameTab"]')
    p.select_option('[name="Columns"]',"3")
    p.check('[name="Proxmox"]')
    save()
    with p.expect_response(lambda r:r.url.endswith("/auth/logout")) as logout:
        button("Sign out")
    assert logout.value.status==303, logout.value.status
    p.wait_for_url(origin+"/")
    p.locator('.directory a').filter(has_text='Edited').wait_for()
    expect(p.locator("body")).to_have_css("background-color", "rgb(17, 34, 51)", timeout=3500)
    p.locator(".directory.compact").wait_for()
    p.locator(".homeMeta time").wait_for()
    assert p.locator(".grid").get_attribute("data-columns")=="3"
    assert p.locator(".entries a").first.get_attribute("target")=="_self"
    p.get_by_text("Readings unavailable").wait_for()
    assert p.locator(".directory .serviceIcon svg").count()==1
    assert session.request.get(origin+"/api/manage/config").status==401
    browser.close()
