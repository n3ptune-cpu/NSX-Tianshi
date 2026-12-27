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
            for query, count in (("AtLaS", 1), ("zzzz", 0), ("", 9)):
                page.locator("input").fill(query)
                assert page.locator("li:visible").count() == count
            print(width, "passed")
            page.close()
        browser.close()


if __name__ == "__main__":
    main()
