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
        p.goto(Path(__file__).with_name("Tianshi-Suite.html").as_uri())
        assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
        assert p.locator('.entries article').count()==45
        print(w, p.evaluate("Array.from(document.querySelectorAll('article')).filter(a=>a.getBoundingClientRect().bottom<=innerHeight).length"), "visible", flush=True)
        p.evaluate("""data.forEach((x,i)=>{x.cat=i<25?1:i<37?0:2;x.name='Long service name for a regional host '+i});filter()""")
        print('long',p.evaluate("Math.round(document.querySelector('.grid').getBoundingClientRect().bottom)"),flush=True)
        p.evaluate("document.querySelector('#compact').checked=true;filter()")
        print('compact',p.evaluate("Math.round(document.querySelector('.grid').getBoundingClientRect().bottom)"),flush=True)
        p.evaluate("data=structuredClone(seed);filter()")
        p.evaluate("""data.push(...Array.from({length:105},(_,i)=>({id:45+i,cat:i%3,name:'Extra '+i,desc:'Service',home:true})));filter()""")
        assert p.locator('article').count()==150
        assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
        p.fill('#query','Extra 104')
        assert p.locator('article').count()==1
        p.evaluate("window.open = u => window.last = u")
        p.fill("#query","a & b")
        assert not p.evaluate("window.last")
        p.press("#query","Enter")
        assert p.evaluate("window.last").endswith("a%20%26%20b")
        assert not p.locator("#update,#host,#options").count()
        assert p.locator("meter").count()==3
        if w>1000:
            assert p.evaluate("Math.abs(document.querySelector('#find').getBoundingClientRect().y-document.querySelector('#reading').getBoundingClientRect().y)<35")
        p.get_by_text("12°C · Clear").wait_for()
        p.route("**/v1/forecast?*", lambda r:r.fulfill(status=503,body=""))
        p.clock.fast_forward(300001)
        p.get_by_text("Stale",exact=False).wait_for()
        assert "12°C" in p.inner_text("#reading")
        p.get_by_role("button",name="Management",exact=True).click()
        p.click("#options")
        p.uncheck("#met")
        p.click("#done")
        p.locator("#reading").wait_for(state="detached")
        assert p.evaluate("timer===null")
        p.get_by_role("button",name="Management",exact=True).click()
        p.click("#add")
        p.fill("#nm","New host")
        p.get_by_text("Save changes").click()
        p.get_by_role("button",name="Home",exact=True).click()
        assert "New host" in p.inner_text("#view")
        def nav(name):
            p.get_by_role('button',name=name,exact=True).click()
            assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
        nav("Management")
        p.click("#options")
        p.select_option("#target","1")
        p.fill("#bg","#123456")
        p.click("#done")
        assert p.evaluate("document.body.style.backgroundColor")!="rgb(18, 52, 86)"
        nav("Status")
        assert p.evaluate("document.body.style.backgroundColor")=="rgb(18, 52, 86)"
        assert p.locator(".warn").count()==1
        p.click("summary")
        p.select_option("#range","7")
        assert p.locator(".warn").count()==0
        assert p.locator(".bars span").count()==21
        nav("Home")
        assert p.evaluate("document.body.style.backgroundColor")!="rgb(18, 52, 86)"
        print(w,"passed")
        p.close()
    b.close()
