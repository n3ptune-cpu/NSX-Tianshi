"""Run with Python Playwright and Chromium installed."""
from pathlib import Path
from shutil import which

from playwright.sync_api import sync_playwright


def main():
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=which("chromium"))
        for width in (360, 1280):
            page = browser.new_page(viewport={"width": width, "height": 800})
            page.goto(Path(__file__).with_name("preview.html").resolve().as_uri())
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
            search = page.get_by_role("searchbox")
            page.keyboard.press("/")
            assert search.evaluate("el => el === document.activeElement")
            assert search.input_value() == ""
            search.fill("quick links")
            assert page.locator("li:visible").count() == 3
            search.fill("  IDENTITY  ")
            assert page.locator("h2:visible").all_text_contents() == ["Services"]
            assert page.get_by_role("status").inner_text() == "1 match"
            search.fill("zzzz")
            assert page.locator("section:visible").count() == 0
            assert "No matches" in page.get_by_role("status").inner_text()
            search.press("Escape")
            assert search.input_value() == ""
            assert page.locator("li:visible").count() == 9
            assert page.locator("section:visible").count() == 3
            for query, count in (("AtLaS", 1), ("zzzz", 0), ("", 9)):
                page.locator("input").fill(query)
                assert page.locator("li:visible").count() == count
            print(width, "passed")
            page.close()
        browser.close()


if __name__ == "__main__":
    main()
