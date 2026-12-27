from pathlib import Path
from playwright.sync_api import sync_playwright
with sync_playwright() as pw:
    b = pw.chromium.launch(executable_path="/usr/bin/chromium")
    for w in (360,768,1280,1920,2560):
        p = b.new_page(viewport={"width":w,"height":900})
        p.set_default_timeout(3000)
        p.on("pageerror", lambda e: print(e))
        p.route("**/v1/search?*", lambda r:r.fulfill(json={"results":[{"latitude":1,"longitude":1,"country_code":"GB","name":"Test"}]}))
        p.route("**/v1/forecast?*", lambda r:r.fulfill(json={"current":{"temperature_2m":12,"weather_code":0,"time":"2026-12-27T13:00"}}))
        p.clock.install()
        p.goto(Path(__file__).with_name("Tianshi-Management.html").as_uri())
        def check():
            assert p.evaluate("document.documentElement.scrollWidth <= innerWidth && document.documentElement.scrollHeight <= innerHeight+1")
        def section(n):
            if w<=760: p.select_option('#mobileMenu',str(n))
            else: p.click(f'[data-menu="{n}"]')
            check()
        check()
        if w>760:
            p.click('#collapse')
            check()
        p.click('#next')
        assert '11–20' in p.inner_text('#pager')
        p.fill('#search','orchard')
        assert p.locator('#scroller article').count()==1
        p.fill('#search','')
        p.select_option('#group','1')
        p.click('#add')
        p.fill('#nm','New host')
        p.get_by_text('Save changes').click()
        assert 'New host' in p.inner_text('#scroller')
        section(1)
        p.click('[data-home="0"]')
        section(2)
        p.select_option('#visibility','yes')
        assert p.locator('#scroller article').count()==3
        for n in (3,4):
            section(n)
            p.fill('#bulletin','Notice <b>'+str(n))
            p.click('#publish')
        section(5)
        p.click('[data-theme="1"]')
        p.fill('#bg','#123456')
        p.click('#done')
        section(6)
        assert 'New host' in p.inner_text('#scroller')
        p.get_by_role('button',name='Status',exact=True).click()
        assert 'Notice <b>3' in p.inner_text('#view') and 'Notice <b>4' in p.inner_text('#view')
        assert p.evaluate("document.body.style.backgroundColor")=="rgb(18, 52, 86)"
        p.get_by_role('button',name='Home',exact=True).click()
        assert 'North' not in p.inner_text('.grid')
        print(w,'passed',flush=True)
        p.close()
    b.close()
