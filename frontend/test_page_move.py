"""Use the disposable access test's fake identity provider and real store."""
from shutil import which
import sys
from urllib.parse import urlparse
from playwright.sync_api import sync_playwright

origin = sys.argv[1]
assert urlparse(origin).hostname == "127.0.0.1"
config = origin + "/api/manage/config"


def open_page(browser, subject):
    session = browser.new_context(ignore_https_errors=True)
    session.set_default_timeout(5000)
    login = session.request.get(origin + "/auth/login", max_redirects=0)
    assert login.status == 303
    callback = login.headers["location"]
    assert callback.startswith("/auth/callback?state=") and callback.endswith("&code=owner")
    response = session.request.get(origin + callback.removesuffix("owner") + subject, max_redirects=0)
    assert response.status == 303
    page = session.new_page()
    page.goto(origin + "/manage/")
    return page


with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=which("chromium"))
    owner = open_page(browser, "owner")
    owner.get_by_role("button", name="Status pages", exact=True).click()
    row = owner.locator("article").filter(has_text="Sample migration")
    row.get_by_text("Services & address", exact=True).click()
    owner.get_by_label("Monitoring network").select_option("lab")
    owner.get_by_label("Add allowed destination").select_option("0")
    owner.get_by_label("IP address or subnet").fill("192.0.2.7")
    owner.once("dialog", lambda d: d.accept())
    owner.get_by_text("Save changes", exact=True).click()
    owner.get_by_text("Saved", exact=True).wait_for()
    editor = open_page(browser, "guest")
    before = editor.request.get(config).text()
    for private in ("192.0.2.0/24", "Offline inventory", "Synthetic endpoint", "KumaImports"):
        assert private not in before
    row.get_by_text("Page monitors", exact=True).click()
    owner.get_by_label("Paused Kuma imports").select_option("kuma-check-17")
    owner.get_by_text("Review import", exact=True).click()
    owner.get_by_label("Check and network").select_option("0")
    owner.get_by_label("I verified this older import").check()
    owner.once("dialog", lambda d: d.accept())
    owner.get_by_text("Move paused check", exact=True).click()
    owner.locator(".pageChecks article").get_by_text("Synthetic endpoint", exact=True).wait_for()
    editor.reload()
    editor.locator("article").filter(has_text="Sample migration").get_by_text("Page monitors").click()
    assert editor.get_by_label("Paused Kuma imports").count() == 0
    editor.get_by_role("button", name="Edit", exact=True).click()
    assert editor.get_by_label("Pinned IP address").input_value() == "192.0.2.7"
    assert editor.get_by_label("Pause checks").is_checked()
    editor.get_by_label("Monitor name").fill("Renamed endpoint")
    editor.get_by_text("Save monitor", exact=True).click()
    editor.get_by_text("Renamed endpoint", exact=True).wait_for()
    browser.close()
