"""Exercise the actual HTTP service in Chromium. No interception or test timeouts in the app."""
import argparse
from playwright.sync_api import sync_playwright, expect


def run(browser, url, full):
    page = browser.new_page(viewport={"width": 1440, "height": 900}, locale="en-US")
    errors = []
    page.on("pageerror", lambda exc: errors.append(str(exc)))
    page.on("response", lambda r: errors.append(f"{r.status} {r.url}") if r.status >= 400
            and not (r.status == 401 and r.url.endswith("/api/session")) else None)
    page.goto(url, wait_until="networkidle")
    for width in (320, 390, 768, 1024, 1440):
        page.set_viewport_size({"width": width, "height": 860})
        assert page.evaluate("document.body.scrollWidth <= innerWidth"), width
    page.locator("#browse").click()
    expect(page.locator("#matches button")).to_have_count(41)
    page.get_by_role("searchbox").fill("SP-41")
    page.locator("#matches button").click()
    expect(page.locator("#panel-title")).to_contain_text("SP-41")
    expect(page.locator("#panel")).to_contain_text("Brass and Limestone")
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
    page.locator("#agents .agent").first.click()
    expect(page.locator("#matches button")).to_have_count(11)
    page.keyboard.press("Escape")
    page.locator(".tabs button").nth(1).click()
    page.locator("#inspect").click()
    expect(page.locator("#panel-title")).to_contain_text("SP-31")
    page.keyboard.press("Escape")
    with page.expect_popup() as popup:
        page.locator(".intro a").click()
    bank = popup.value
    bank.on("pageerror", lambda exc: errors.append(str(exc)))
    bank.set_viewport_size({"width": 390, "height": 844})
    bank.get_by_test_id("sign-in-submit").click()
    expect(bank.get_by_test_id("home-balance")).to_contain_text("9,500")
    bank.get_by_test_id("nav-transfers").click()
    bank.get_by_test_id("transfer-amount").fill("125.50")
    bank.get_by_test_id("transfer-review").click()
    bank.get_by_test_id("transfer-confirm").click()
    expect(bank.get_by_test_id("transfer-receipt")).to_be_visible()
    bank.reload()
    expect(bank.get_by_test_id("transfer-receipt")).to_be_visible()
    expect(bank.locator("#related")).to_have_attribute("href", "/#SP-08")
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
    print("Report, replay, mobile transfer, reload, RTL and reset passed", flush=True)
    page.locator(".intro button").click()
    page.locator("#language").select_option("ar")
    expect(page.locator("#caption")).to_have_attribute("lang","ar", timeout=12000)
    page.locator("#playback").click()
    expect(page.locator("#playback")).to_have_attribute("aria-label", "Resume")
    page.locator("#playback").click()
    page.locator("#theatre [data-close]").click()
    if not full:
        page.set_viewport_size({"width":390, "height":844})
    mode = "all" if full else "highlights"
    page.locator(f'[data-show="{mode}"]').click()
    expect(page.locator("#again-end, #retry-show")).to_be_visible(timeout=650000 if full else 140000)
    assert page.locator("#again-end").is_visible()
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
        browser = pw.chromium.launch(channel="chrome" if args.chrome else None, headless=True)
        try:
            run(browser, args.url, args.full)
        finally:
            browser.close()
