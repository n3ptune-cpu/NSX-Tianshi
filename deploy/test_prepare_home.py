from pathlib import Path
from shutil import which
from tempfile import TemporaryDirectory
from playwright.sync_api import sync_playwright
from prepare_home import prepare, preview

groups = [{"Tools": [
    {"DNS": {"href": "https://example.invalid/private", "widget": {"key": "secret"}}},
    {"Bad": {"href": "https://user:pass@example.invalid"}},
    {"Kuma": {"href": "https://old.invalid", "widget": {"type": "uptimekuma"}}},
    {"</script><script>window.injected=true</script>": {"href": "https://example.invalid/?token=secret"}},
]}]
draft, view, review = prepare(groups)
one, = draft["Services"]
assert one["Paused"] and not one["Published"] and not one["ShowHome"]
assert len(review) == 3 and "secret" not in str(draft) and "pass@" not in str(draft)
html = preview(view, Path("frontend/dist/home"))
assert "secret" not in html and "example.invalid" not in html and "old.invalid" not in html
with TemporaryDirectory() as tmp, sync_playwright() as pw:
    path = Path(tmp) / "preview.html"
    path.write_text(html)
    browser = pw.chromium.launch(executable_path=which("chromium"))
    page = browser.new_page()
    page.goto(path.as_uri())
    page.locator(".entries a").first.wait_for(timeout=5000)
    assert page.locator(".entries a").count() == 4
    assert not page.evaluate("window.injected")
    page.fill("input[type=search]", "DNS")
    assert page.locator(".entries a").count() == 1
    page.locator(".entries a").click()
    assert len(page.context.pages) == 1
    browser.close()
print("Private preview passed")
