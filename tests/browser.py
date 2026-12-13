"""Exercise the actual HTTP service in Chromium. No interception or test timeouts in the app."""

import argparse
from playwright.sync_api import sync_playwright, expect


def run(browser, url, full):
    page = browser.new_page(viewport={"width": 1440, "height": 900}, locale="en-US")
    errors = []
    page.on("pageerror", lambda exc: errors.append(str(exc)))
    page.on(
        "response",
        lambda r: (
            errors.append(f"{r.status} {r.url}")
            if r.status >= 400
            and not (r.status == 401 and r.url.endswith("/api/session"))
            else None
        ),
    )
    url = url.rstrip("/")
    page.goto(url + "/en/", wait_until="networkidle")
    page.set_default_timeout(12000)
    for width in (320, 390, 768, 1024, 1440):
        page.set_viewport_size({"width": width, "height": 860})
        assert page.evaluate("document.body.scrollWidth <= innerWidth"), width
    expect(page.locator(".stats [data-total]")).to_have_text("17h 39m")
    results = page.locator("#results")
    expect(results.locator("h2")).to_have_text("What six AI agents built for ≈ $289")
    expect(results.locator("dd")).to_have_text(["41", "17h 39m", "3", "1"])
    summary = results.locator("summary")
    expect(summary).to_have_text("How we measured it")
    expect(results.locator("#checks")).to_be_hidden()
    summary.press("Enter")
    expect(results.locator("#checks > div")).to_have_count(5)
    expect(results.locator("#checks")).to_be_visible()
    expect(page.locator("[data-agents-total]")).to_have_text("29h 02m")
    expect(page.locator(".stats [data-cost]")).to_have_text("≈ $289.17")
    expect(page.locator("#exact-usage")).to_have_text("18,536.58 glyphs")
    expect(page.locator("#cost-basis")).to_contain_text("USD 39 per 2,500 glyphs")
    summary.press("Space")
    expect(results.locator("#cost-basis")).to_be_hidden()
    expect(
        page.locator('#links a[href="#testing"], #links a[href="#library"]')
    ).to_have_count(0)
    page.locator('#links a[href$="/en/artifacts/"]').click()
    expect(page.locator(".directory-grid a")).to_have_count(41)
    expect(page.locator("#qa-reports")).to_be_hidden()
    for group, count in (("requirements", 33), ("pix", 121), ("development", 303)):
        page.locator(f'#categories [data-group="{group}"]').click()
        expect(page.locator("#count")).to_contain_text(f"{count} files")
        expect(page.locator(f"#files .cover.{group}")).to_have_count(6)
    page.locator('#categories [data-group="qa"]').click()
    expect(page.locator("#artifact-files")).to_be_hidden()
    expect(page.locator("#report-count")).to_contain_text("36 reports")
    page.locator('a[href="#testing-files"]').click()
    expect(page.locator("#count")).to_contain_text("822 files")
    expect(page.locator("#files .cover.qa")).to_have_count(6)
    page.locator('#artifact-files a[href="#testing"]').click()
    page.locator(".release-card").click()
    expect(page.locator(".test-case")).to_have_count(5)
    expect(page.locator(".test-case .passed")).to_have_count(5)
    expect(page.locator(".journey-cards a")).to_have_count(3)
    page.locator(".test-case .jump").click()
    expect(page.locator(".comparison tbody tr")).to_have_count(3)
    page.locator(".test-case a").first.click()
    expect(page.locator(".paper h1")).to_contain_text("rehearsal")
    page.locator("#reader-back").click()
    expect(page.locator(".test-case")).to_have_count(5)
    page.keyboard.press("Escape")
    page.wait_for_url("**/#testing")
    expect(page.locator("#qa-reports")).to_be_visible()
    page.locator('#review-filter [data-outcome="all"]').click()
    expect(page.locator("#report-count")).to_contain_text("45 reports")
    page.locator('#review-filter [data-outcome="rework"]').click()
    expect(page.locator("#report-count")).to_contain_text("9 reports")
    page.locator("#report-search").fill("SP-32")
    expect(page.locator(".review-row")).to_have_count(2)
    page.locator(".review-row").first.click()
    expect(page.locator(".test-case")).to_have_count(11)
    page.locator(".run-links a").last.click()
    expect(page.locator(".test-case .partial")).to_have_count(9)
    expect(page.locator(".test-case .failed")).to_have_count(1)
    expect(page.locator(".test-case .passed")).to_have_count(3)
    expect(page.locator(".caution")).to_be_visible()
    page.keyboard.press("Escape")
    page.locator('.directory-grid a[href$="/sp-41/"]').click()
    expect(page.locator(".story .kicker")).to_contain_text("SP-41")
    for code in ("fr", "ar", "en"):
        page.wait_for_load_state("networkidle")
        page.locator("#site-language").select_option(code)
        page.wait_for_url(f"**/{code}/artifacts/sp-41/")
        expect(page.locator("html")).to_have_attribute("lang", code)
        assert page.locator("h1").inner_text().strip()
        assert page.evaluate("document.body.scrollWidth <= innerWidth")
    expect(
        page.locator('#evidence a[href$="#file/SP-41/qa-b/qa-report.json"]')
    ).to_have_count(1)
    page.locator('#evidence a[href$="#file/SP-41/design-handoff.md"]').click()
    expect(page.locator(".paper h1")).to_contain_text("Brass & Limestone")
    page.locator('.paper a[href="#file/SP-41/home-1440.png"]').first.click()
    expect(page.locator("#preview img")).to_be_visible()
    page.keyboard.press("Escape")
    page.locator('#categories [data-group="pix"]').click()
    page.locator("#format").select_option("html")
    expect(page.locator("#files .asset")).to_have_count(6)
    page.locator("#files .asset").first.click()
    expect(
        page.frame_locator("#preview iframe").locator("main>section>svg")
    ).to_be_visible()
    page.keyboard.press("Escape")
    page.locator("#format").select_option("")
    page.locator('#categories [data-group="all"]').click()
    page.locator("#file-search").fill("SP-01/requirements")
    expect(page.locator("#files .asset")).to_have_count(1)
    page.locator("#files .asset").click()
    expect(page.locator(".paper table").first).to_be_visible()
    page.locator(".contents summary").click()
    page.locator(".contents button").last.click()
    expect(page.locator(".paper h2").last).to_be_focused()
    page.keyboard.press("Escape")
    page.goto(url + "/en/build/", wait_until="networkidle")
    expect(page.locator("#lanes .track button")).to_have_count(114)
    expect(page.locator('#lanes [title*="Released"]')).to_have_count(0)
    page.locator("#browse").click()
    expect(page.locator("#matches button")).to_have_count(41)
    page.get_by_role("searchbox", name="Search tasks").fill("SP-41")
    page.locator("#matches button").click()
    expect(page.locator("#panel-title")).to_contain_text("SP-41")
    expect(page.locator('#panel a[href$="/en/artifacts/sp-41/"]')).to_have_count(1)
    page.keyboard.press("Escape")
    page.locator("#rewind").click()
    expect(page.locator("#completed")).to_have_text("0 / 41 complete")
    page.locator("#run").click()
    page.wait_for_timeout(1200)
    page.locator("#run").click()
    assert int(page.locator("#seek").input_value()) > 0
    page.locator("#seek").press("End")
    expect(page.locator("#completed")).to_have_text("41 / 41 complete")
    page.locator("#board .more").click()
    expect(page.locator("#panel .ticket-row")).to_have_count(41)
    page.keyboard.press("Escape")
    page.locator("#time-switch").click()
    expect(page.locator("#lanes .lane")).to_have_count(6)
    page.goto(url + "/en/", wait_until="networkidle")
    page.locator("#agents .agent").first.click()
    expect(page.locator("#matches button")).to_have_count(11)
    page.keyboard.press("Escape")
    page.goto(url + "/en/demo/", wait_until="networkidle")
    page.locator(".tabs button").nth(1).click()
    page.locator("#inspect").click()
    expect(page.locator("#panel-title")).to_contain_text("SP-31")
    page.keyboard.press("Escape")
    page.goto(url + "/en/", wait_until="networkidle")
    with page.expect_popup() as popup:
        page.locator(".intro a").click()
    bank = popup.value
    bank.on("pageerror", lambda exc: errors.append(str(exc)))
    bank.set_viewport_size({"width": 390, "height": 844})
    bank.get_by_test_id("sign-in-submit").click()
    expect(bank.get_by_test_id("home-balance")).to_contain_text("9,500")
    bank.get_by_test_id("nav-accounts").press("Enter")
    expect(bank.locator("#customer-view h2:focus-visible")).to_have_css(
        "outline-style", "solid"
    )
    bank.keyboard.press("Tab")
    expect(bank.locator("#customer-view a:focus-visible")).to_have_css(
        "outline-style", "solid"
    )
    bank.get_by_test_id("nav-transfers").click()
    bank.get_by_test_id("transfer-amount").fill("125.50")
    bank.get_by_test_id("transfer-review").click()
    bank.get_by_test_id("transfer-confirm").click()
    expect(bank.get_by_test_id("transfer-receipt")).to_be_visible()
    bank.reload()
    expect(bank.get_by_test_id("transfer-receipt")).to_be_visible()
    assert (
        bank.locator("#related").get_attribute("href").endswith("/en/artifacts/sp-08/")
    )
    bank.get_by_test_id("language-select").select_option("ar")
    expect(bank.locator("html")).to_have_attribute("dir", "rtl")
    assert bank.evaluate("document.body.scrollWidth <= innerWidth")
    bank.get_by_test_id("language-select").select_option("fr")
    expect(bank.locator("html")).to_have_attribute("lang", "fr")
    bank.once("dialog", lambda dialog: dialog.accept())
    bank.locator("#reset-demo").click()
    bank.get_by_test_id("sign-in-submit").click()
    bank.get_by_test_id("language-select").select_option("en")
    expect(bank.get_by_test_id("home-balance")).to_contain_text("9,500")
    expect(bank.locator("#customer-view")).to_contain_text("7,500")
    bank.close()
    for code, direction, title in [
        ("ar", "rtl", "مخرجات المشروع"),
        ("fr", "ltr", "Livrables du projet"),
    ]:
        page.goto(url + "/en/artifacts/", wait_until="networkidle")
        page.locator("#site-language").select_option(code)
        page.wait_for_url(f"**/{code}/artifacts/")
        expect(page.locator("html")).to_have_attribute("lang", code)
        expect(page.locator("html")).to_have_attribute("dir", direction)
        expect(page.locator("#artifacts h1")).to_have_text(title)
        expect(page.locator("#qa-reports .report-heading h3")).to_have_text(
            "تقارير الاختبار" if code == "ar" else "Rapports de test"
        )
        expect(page.locator("#files .asset")).to_have_count(6)
        for width in (320, 390, 768, 1440):
            page.set_viewport_size({"width": width, "height": 864})
            assert page.evaluate("document.body.scrollWidth <= innerWidth"), (
                code,
                width,
            )
        page.goto(url + f"/{code}/", wait_until="networkidle")
        with page.expect_popup() as popup:
            page.locator(".intro a").click()
        localized = popup.value
        expect(localized.locator("#language-select")).to_have_value(code)
        expect(localized.locator("html")).to_have_attribute("dir", direction)
        localized.close()
    page.goto(url + "/#file/SP-01/requirements.md", wait_until="networkidle")
    expect(page.locator(".paper h1").first).to_be_visible()
    page.keyboard.press("Escape")
    page.wait_for_url("**/#requirements")
    expect(page.locator('#categories [data-group="requirements"]')).to_have_attribute(
        "aria-pressed", "true"
    )
    for section, group in (("testing", "qa"), ("design", "pix"), ("library", "all")):
        page.goto(url + "/#" + section, wait_until="networkidle")
        expect(page.locator(f'#categories [data-group="{group}"]')).to_have_attribute(
            "aria-pressed", "true"
        )
    page.goto(url + "/#SP-13", wait_until="networkidle")
    page.wait_for_url("**/en/artifacts/sp-13/")
    expect(page.locator(".story .kicker")).to_contain_text("SP-13")
    page.goto(url + "/en/", wait_until="networkidle")
    print(
        "Report, library, replay, mobile transfer, languages and reset passed",
        flush=True,
    )
    page.locator(".intro button").click()
    page.locator("#language").select_option("ar")
    expect(page.locator("#caption")).to_have_attribute("lang", "ar", timeout=12000)
    page.locator("#playback").click()
    expect(page.locator("#playback")).to_have_attribute("aria-label", "Resume")
    page.locator("#playback").click()
    page.locator("#theatre [data-close]").click()
    page.goto(url + "/en/demo/", wait_until="networkidle")
    if not full:
        page.set_viewport_size({"width": 390, "height": 844})
    mode = "all" if full else "highlights"
    page.locator(f'[data-show="{mode}"]').click()
    tour = page.frame_locator("#stage iframe")
    for level in ("h1", "h2"):
        heading = tour.locator(f'#customer-view {level}[tabindex="-1"]:focus')
        expect(heading).to_have_css("outline-style", "none", timeout=25000)
    expect(tour.get_by_test_id("transfer-amount")).to_have_css(
        "outline-style", "solid", timeout=90000 if full else 30000
    )
    expect(page.locator("#again-end, #retry-show")).to_be_visible(
        timeout=650000 if full else 140000
    )
    assert page.locator("#again-end").is_visible()
    expect(page.locator(".outro [data-cost]")).to_have_text("≈ $289.17")
    page.locator("#list-end").click()
    expect(page.locator("#matches button")).to_have_count(41)
    assert not errors, errors
    print(f"Presentation passed ({mode})")
    page.close()


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--url", default="http://127.0.0.1:8080")
    parser.add_argument("--chrome", action="store_true")
    parser.add_argument("--full", action="store_true")
    args = parser.parse_args()
    with sync_playwright() as pw:
        browser = pw.chromium.launch(
            channel="chrome" if args.chrome else None, headless=True
        )
        try:
            run(browser, args.url, args.full)
        finally:
            browser.close()
