from pathlib import Path
from playwright.sync_api import sync_playwright

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path="/usr/bin/chromium")
    for width in (360, 1280):
        p = browser.new_page(viewport={"width": width, "height": 800})
        errors = []
        p.on("pageerror", lambda e: errors.append(str(e)))
        p.set_default_timeout(2500)
        p.goto(Path(__file__).with_name("Tianshi.html").as_uri())

        def tab(name):
            p.get_by_role("button", name=name, exact=True).click()
            assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")

        tab("Home")
        p.fill("#query", "atLas")
        assert p.locator("article").count() == 1
        tab("Management")
        tab("+ Add service")
        p.fill("#nm", "Private test")
        tab("Save changes")
        tab("Status")
        assert "Private test" not in p.inner_text("#view")
        tab("Management")
        p.locator("[data-id]").last.click()
        p.check("#pub")
        p.fill("#alias", "Example <b>site</b>")
        tab("Save changes")
        tab("Status")
        text = p.inner_text("#view")
        assert "Example <b>site</b>" in text and "No readings" in text
        assert "Private test" not in text
        tab("Home")
        assert "Private test" in p.inner_text("#view")
        tab("Reset demo")
        assert p.locator("article").count() == 9
        assert not errors, errors
        print(width, "passed")
        p.close()
    browser.close()
