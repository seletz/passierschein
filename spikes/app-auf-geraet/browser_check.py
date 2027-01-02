"""Run the app of the spike in a headless Chromium with a fresh profile.

The script never subscribes to a push service. It hands the push event to the
service worker through the DevTools protocol. Chromium is not Safari: the
result says that the code runs, not how iOS behaves.

:usage: uvx --with playwright==1.66.0 python browser_check.py <demo binary> <out.png>
"""

import subprocess
import sys

from playwright.sync_api import sync_playwright


def main() -> None:
    """Start the demo server, check the app and take a screenshot."""
    srv = subprocess.Popen([sys.argv[1]], stdout=subprocess.PIPE, text=True)
    try:
        base = srv.stdout.readline().strip()
        with sync_playwright() as p:
            browser = p.chromium.launch(channel="chromium")
            ctx = browser.new_context(viewport={"width": 390, "height": 760}, device_scale_factor=2)
            ctx.grant_permissions(["notifications"], origin=base)
            page = ctx.new_page()
            problems = []
            page.on("console", lambda m: problems.append(m.text) if m.type in ("error", "warning") else None)
            page.on("pageerror", lambda e: problems.append(str(e)))
            cdp = ctx.new_cdp_session(page)
            regs = []
            cdp.on("ServiceWorker.workerRegistrationUpdated", lambda e: regs.extend(e["registrations"]))
            cdp.send("ServiceWorker.enable")
            page.goto(base)
            page.evaluate("navigator.serviceWorker.ready.then(() => true)")
            page.wait_for_selector("section")
            print("measured: status:", page.inner_text("#status"))
            print("measured: checked boxes:", page.locator("input:checked").count())
            man = cdp.send("Page.getAppManifest")
            print("measured: manifest errors:", man["errors"])
            page.screenshot(path=sys.argv[2])
            page.wait_for_timeout(500)
            for data in ('{"web_push":8030,"notification":{"title":"geheim: datenbank-dev"}}', ""):
                cdp.send("ServiceWorker.deliverPushMessage",
                         {"origin": base, "registrationId": regs[-1]["registrationId"], "data": data})
                page.wait_for_timeout(700)
                shown = page.evaluate(
                    "navigator.serviceWorker.ready.then(r => r.getNotifications())"
                    ".then(l => l.map(n => [n.title, n.body]))")
                print("measured: push", repr(data), "-> notifications", shown)
            srv.terminate()
            srv.wait()
            page.evaluate("document.dispatchEvent(new Event('visibilitychange'))")
            page.wait_for_timeout(500)
            print("measured: daemon gone, open page:", page.inner_text("#status"), "| cards:", page.locator("section").count())
            try:
                page.goto(base, timeout=5000)
                print("measured: daemon gone, new start: page loads")
            except Exception as e:  # the spike only prints the reason
                print("measured: daemon gone, new start:", str(e).splitlines()[0])
            print("measured: console problems:", problems)
            browser.close()
    finally:
        srv.kill()


main()
